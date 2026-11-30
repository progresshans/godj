package definition

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"unicode/utf8"

	"github.com/progresshans/godj/internal/identifiers"
	"github.com/progresshans/godj/internal/migrationgraph"
	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/schema/ir"
)

// Encode snapshots and validates one current migration, then returns its
// deterministic current-format definition document. The returned document is
// compact JSON with exactly one trailing newline.
func Encode(producer Producer, migration migrations.Migration) ([]byte, error) {
	if err := preflightEncodingResources(producer, migration); err != nil {
		return nil, err
	}
	snapshot := cloneMigration(migration)
	sort.Slice(snapshot.Dependencies, func(left, right int) bool {
		if snapshot.Dependencies[left].App != snapshot.Dependencies[right].App {
			return snapshot.Dependencies[left].App < snapshot.Dependencies[right].App
		}
		return snapshot.Dependencies[left].Name < snapshot.Dependencies[right].Name
	})
	if err := validateEncodingInput(producer, snapshot); err != nil {
		return nil, err
	}

	document := definitionDocument{
		FormatVersion: DefinitionFormatVersion,
		Producer: producerDocument{
			Name:    producer.Name,
			Version: producer.Version,
		},
		Migration: migrationDocument{
			App:          snapshot.App,
			Name:         snapshot.Name,
			Dependencies: make([]dependencyDocument, len(snapshot.Dependencies)),
		},
	}
	for index, dependency := range snapshot.Dependencies {
		document.Migration.Dependencies[index] = dependencyDocument{
			App:  dependency.App,
			Name: dependency.Name,
		}
	}
	var err error
	document.Migration.Operations, err = encodeOperationList("migration.operations", snapshot.Operations)
	if err != nil {
		return nil, err
	}

	encoded, err := json.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("encode migration definition: marshal canonical document: %w", err)
	}
	actualDocumentBytes := uint64(len(encoded)) + 1
	if actualDocumentBytes > MaxDocumentBytes {
		return nil, encodeFailure(
			"document",
			"document_bytes resource limit exceeded: got %d, maximum %d",
			actualDocumentBytes,
			MaxDocumentBytes,
		)
	}
	if slices.ContainsFunc(snapshot.Operations, func(op migrations.Operation) bool {
		_, separated := op.(migrations.SeparateDatabaseAndState)
		return separated
	}) {
		// A valid collection of bounded child operations can still exceed
		// the wire depth or aggregate JSON value count once nested.
		parser := jsonParser{data: encoded}
		if _, err := parser.parseValue(nil, 0); err != nil {
			return nil, encodeFailure("document", "invalid nested operation encoding: %v", err)
		}
		if failure := parser.resourceFailure; failure != nil {
			detail := materializeJSONFailure(*failure).context
			return nil, encodeFailure(detail.JSONPointer, "%s resource limit exceeded: got %d, maximum %d", detail.Limit, detail.Actual, detail.Maximum)
		}
	}
	return append(encoded, '\n'), nil
}

func createModelFieldsLimitFailure(operationIndex, actual int) error {
	return encodeFailure(
		fmt.Sprintf("migration.operations[%d].model.fields", operationIndex),
		"fields_per_create_model resource limit exceeded: got %d, maximum %d",
		actual,
		MaxFieldsPerCreateModel,
	)
}

type separateDocument struct {
	Kind               string `json:"kind"`
	AppLabel           string `json:"app_label"`
	DatabaseOperations []any  `json:"database_operations"`
	StateOperations    []any  `json:"state_operations"`
}

func encodeOperationList(path string, operations []migrations.Operation) ([]any, error) {
	documents := make([]any, len(operations))
	for index, operation := range operations {
		value, err := encodeOperationDocument(fmt.Sprintf("%s[%d]", path, index), operation)
		if err != nil {
			return nil, err
		}
		documents[index] = value
	}
	return documents, nil
}

func encodeOperationDocument(path string, operation migrations.Operation) (any, error) {
	switch value := operation.(type) {
	case migrations.SeparateDatabaseAndState:
		db, err := encodeOperationList(path+".database_operations", value.DatabaseOperations)
		if err != nil {
			return nil, err
		}
		state, err := encodeOperationList(path+".state_operations", value.StateOperations)
		if err != nil {
			return nil, err
		}
		return separateDocument{Kind: "separate_database_and_state", AppLabel: value.AppLabel, DatabaseOperations: db, StateOperations: state}, nil
	case migrations.RunSQL:
		body, err := appendCanonicalRunSQL(nil, value)
		if err != nil {
			return nil, err
		}
		return json.RawMessage(body), nil
	case migrations.RunData:
		return dataOperationDocument(value)
	case migrations.AddManyToMany, migrations.RemoveManyToMany, migrations.RenameManyToMany, migrations.AlterManyToMany:
		return manyOperationDocument(operation), nil
	case migrations.CreateModel:
		return modelOperationDocument{
			Kind:     "create_model",
			AppLabel: value.AppLabel,
			Model:    encodeModel(value.Model),
		}, nil
	case migrations.RenameModel:
		return renameModelDocument{Kind: "rename_model", AppLabel: value.AppLabel, Before: encodeModel(value.Before), After: encodeModel(value.After)}, nil
	case migrations.DeleteModel:
		return modelOperationDocument{
			Kind: "delete_model", AppLabel: value.AppLabel, Model: encodeModel(value.Model), BeforeModel: value.BeforeModel,
		}, nil
	case migrations.AddField:
		return addFieldDocument{
			Kind:        "add_field",
			AppLabel:    value.AppLabel,
			ModelName:   value.ModelName,
			Field:       encodeField(value.Field),
			BeforeField: value.BeforeField,
		}, nil
	case migrations.RemoveField:
		return addFieldDocument{
			Kind:        "remove_field",
			AppLabel:    value.AppLabel,
			ModelName:   value.ModelName,
			Field:       encodeField(value.Field),
			BeforeField: value.BeforeField,
		}, nil
	case migrations.AddConstraint:
		return constraintDocument{Kind: "add_constraint", AppLabel: value.AppLabel, ModelName: value.ModelName, Constraint: value.Constraint}, nil
	case migrations.RemoveConstraint:
		return constraintDocument{Kind: "remove_constraint", AppLabel: value.AppLabel, ModelName: value.ModelName, Constraint: value.Constraint}, nil
	case migrations.RenameField:
		return alterFieldDocument{Kind: "rename_field", AppLabel: value.AppLabel, ModelName: value.ModelName, Before: encodeField(value.Before), After: encodeField(value.After)}, nil
	case migrations.AlterField:
		return alterFieldDocument{
			Kind: "alter_field", AppLabel: value.AppLabel, ModelName: value.ModelName,
			Before: encodeField(value.Before), After: encodeField(value.After),
		}, nil
	default:
		return nil, encodeFailure(
			path,
			"unsupported operation type %T",
			operation,
		)
	}
}

func validateEncodingInput(producer Producer, migration migrations.Migration) error {
	if producer.Name == "" {
		return encodeFailure("producer.name", "empty producer name")
	}
	if !utf8.ValidString(producer.Name) {
		return encodeFailure("producer.name", "producer name is not valid UTF-8")
	}
	if producer.Version == "" {
		return encodeFailure("producer.version", "empty producer version")
	}
	if !utf8.ValidString(producer.Version) {
		return encodeFailure("producer.version", "producer version is not valid UTF-8")
	}
	if !identifiers.SQL(migration.App) {
		return encodeFailure("migration.app", "invalid current app identity %q", migration.App)
	}
	if migration.Name == "" {
		return encodeFailure("migration.name", "empty migration name")
	}
	if !utf8.ValidString(migration.Name) {
		return encodeFailure("migration.name", "migration name is not valid UTF-8")
	}

	for index, dependency := range migration.Dependencies {
		path := fmt.Sprintf("migration.dependencies[%d]", index)
		if !identifiers.SQL(dependency.App) {
			return encodeFailure(path+".app", "invalid current app identity %q", dependency.App)
		}
		if dependency.Name == "" {
			return encodeFailure(path+".name", "empty migration name")
		}
		if !utf8.ValidString(dependency.Name) {
			return encodeFailure(path+".name", "migration name is not valid UTF-8")
		}
		if dependency == migration.Key() {
			return encodeFailure(path, "self dependency %s.%s", dependency.App, dependency.Name)
		}
		if index != 0 && dependency == migration.Dependencies[index-1] {
			return encodeFailure(path, "duplicate dependency %s.%s", dependency.App, dependency.Name)
		}
	}

	return validateEncodingOperations("migration.operations", migration.App, migration.Operations)
}

func validateEncodingOperations(ownerPath, app string, operations []migrations.Operation) error {
	for index, operation := range operations {
		path := fmt.Sprintf("%s[%d]", ownerPath, index)
		switch value := operation.(type) {
		case migrations.SeparateDatabaseAndState:
			if value.App() != app {
				return encodeFailure(path, "separated operation belongs to another application")
			}
			if err := validateEncodingOperations(path+".database_operations", app, value.DatabaseOperations); err != nil {
				return err
			}
			if err := validateEncodingOperations(path+".state_operations", app, value.StateOperations); err != nil {
				return err
			}
		case migrations.AddManyToMany, migrations.RemoveManyToMany, migrations.RenameManyToMany, migrations.AlterManyToMany:
			doc := manyOperationDocument(operation)
			if doc.AppLabel != app || !validManyOperation(doc) {
				return encodeFailure(path, "ManyToMany requires exact normalized declarations and an unchanged rename binding")
			}
		case migrations.RunData:
			if _, err := value.Normalized(); err != nil || value.App() != app {
				return encodeFailure(path, "invalid data operation or app identity")
			}
		case migrations.RunSQL:
			if err := value.Validate(); err != nil || value.App() != app {
				return encodeFailure(path, "invalid RunSQL or app identity")
			}
		case migrations.CreateModel:
			if err := validateModelOperation(path, "model", app, value.AppLabel, value.Model); err != nil {
				return err
			}
		case migrations.RenameModel:
			if err := validateModelOperation(path, "before", app, value.AppLabel, value.Before); err != nil {
				return err
			}
			if err := validateModelOperation(path, "after", app, value.AppLabel, value.After); err != nil {
				return err
			}
			if _, err := migrationgraph.NewModelRename(value.AppLabel, value.Before, value.After); err != nil {
				return encodeFailure(path, "invalid model rename: %v", err)
			}
		case migrations.DeleteModel:
			if value.BeforeModel != "" && (!identifiers.SQL(value.BeforeModel) || value.BeforeModel == value.Model.Name) {
				return encodeFailure(path+".before_model", "invalid model insertion anchor %q", value.BeforeModel)
			}
			if err := validateModelOperation(path, "model", app, value.AppLabel, value.Model); err != nil {
				return err
			}
		case migrations.AddField:
			if value.AppLabel != app {
				return encodeFailure(path+".app_label", "operation app %q does not match migration app %q", value.AppLabel, app)
			}
			if !identifiers.SQL(value.ModelName) {
				return encodeFailure(path+".model_name", "invalid current model identity %q", value.ModelName)
			}
			if !fullyNormalizedAddField(value.AppLabel, value.Field) {
				return encodeFailure(path+".field", "field is not exact current normalized IR")
			}
			if value.BeforeField != "" && (!identifiers.SQL(value.BeforeField) || value.BeforeField == value.Field.Name) {
				return encodeFailure(path+".before_field", "invalid AddField insertion anchor %q", value.BeforeField)
			}
			if err := validateFieldWireRange(value.Field, path+".field"); err != nil {
				return err
			}
		case migrations.RemoveField:
			if value.AppLabel != app {
				return encodeFailure(path+".app_label", "operation app %q does not match migration app %q", value.AppLabel, app)
			}
			if !identifiers.SQL(value.ModelName) {
				return encodeFailure(path+".model_name", "invalid current model identity %q", value.ModelName)
			}
			if !fullyNormalizedAddField(value.AppLabel, value.Field) {
				return encodeFailure(path+".field", "field is not exact current normalized IR")
			}
			if value.BeforeField != "" && (!identifiers.SQL(value.BeforeField) || value.BeforeField == value.Field.Name) {
				return encodeFailure(path+".before_field", "invalid RemoveField insertion anchor %q", value.BeforeField)
			}
			if err := validateFieldWireRange(value.Field, path+".field"); err != nil {
				return err
			}
		case migrations.AddConstraint:
			if value.AppLabel != app || !validConstraintDefinition(value.ModelName, value.Constraint) {
				return encodeFailure(path, "AddConstraint requires a model and named unique logical fields")
			}
		case migrations.RemoveConstraint:
			if value.AppLabel != app || !validConstraintDefinition(value.ModelName, value.Constraint) {
				return encodeFailure(path, "RemoveConstraint requires the complete historical unique constraint")
			}
		case migrations.RenameField:
			if value.AppLabel != app || !identifiers.SQL(value.ModelName) || ir.ValidateFieldRename(value.Before, value.After) != nil {
				return encodeFailure(path, "RenameField requires the same normalized field under a new identity")
			}
			if err := validateFieldWireRange(value.Before, path+".before"); err != nil {
				return err
			}
			if err := validateFieldWireRange(value.After, path+".after"); err != nil {
				return err
			}
		case migrations.AlterField:
			if value.AppLabel != app || !validAlterFieldDefinition(value) {
				return encodeFailure(path, "AlterField requires exact normalized fields with a supported single-facet change")
			}
			if err := validateFieldWireRange(value.Before, path+".before"); err != nil {
				return err
			}
			if err := validateFieldWireRange(value.After, path+".after"); err != nil {
				return err
			}
		default:
			return encodeFailure(path, "unsupported operation type %T", operation)
		}
	}
	return nil
}

func validateModelOperation(path, member, app, label string, model ir.Model) error {
	if label != app {
		return encodeFailure(path+".app_label", "operation app %q does not match migration app %q", label, app)
	}
	if !fullyNormalizedCreateModel(label, model) {
		return encodeFailure(path+"."+member, "model is not exact current normalized IR")
	}
	for fieldIndex, field := range model.Fields {
		if err := validateFieldWireRange(field, fmt.Sprintf("%s.%s.fields[%d]", path, member, fieldIndex)); err != nil {
			return err
		}
	}
	return nil
}

func validateFieldWireRange(field ir.Field, path string) error {
	if field.MaxLength < 0 || int64(field.MaxLength) > maximumWireLength {
		return encodeFailure(path+".max_length", "max_length is outside current wire range: %d", field.MaxLength)
	}
	return nil
}

func encodeFailure(path, format string, arguments ...any) error {
	return fmt.Errorf("encode migration definition %s: %s", path, fmt.Sprintf(format, arguments...))
}

type definitionDocument struct {
	FormatVersion int64             `json:"format_version"`
	Producer      producerDocument  `json:"producer"`
	Migration     migrationDocument `json:"migration"`
}

type producerDocument struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type migrationDocument struct {
	App          string               `json:"app"`
	Name         string               `json:"name"`
	Dependencies []dependencyDocument `json:"dependencies"`
	Operations   []any                `json:"operations"`
}

type dependencyDocument struct {
	App  string `json:"app"`
	Name string `json:"name"`
}

type renameModelDocument struct {
	Kind     string        `json:"kind"`
	AppLabel string        `json:"app_label"`
	Before   modelDocument `json:"before"`
	After    modelDocument `json:"after"`
}

type modelOperationDocument struct {
	Kind        string        `json:"kind"`
	AppLabel    string        `json:"app_label"`
	Model       modelDocument `json:"model"`
	BeforeModel string        `json:"before_model,omitempty"`
}

type addFieldDocument struct {
	Kind        string        `json:"kind"`
	AppLabel    string        `json:"app_label"`
	ModelName   string        `json:"model_name"`
	Field       fieldDocument `json:"field"`
	BeforeField string        `json:"before_field,omitempty"`
}

type modelDocument struct {
	Name              string                `json:"name"`
	GoName            string                `json:"go_name"`
	DBTable           string                `json:"db_table"`
	Fields            []fieldDocument       `json:"fields"`
	UniqueConstraints []ir.UniqueConstraint `json:"unique_constraints,omitempty"`
	ManyToMany        []ir.ManyToManyField  `json:"many_to_many,omitempty"`
}

type fieldDocument struct {
	Name         string            `json:"name"`
	GoName       string            `json:"go_name"`
	Column       string            `json:"column"`
	Kind         ir.FieldKind      `json:"kind"`
	PrimaryKey   bool              `json:"primary_key"`
	Nullable     bool              `json:"nullable"`
	Blank        bool              `json:"blank,omitempty"`
	NonEditable  bool              `json:"non_editable,omitempty"`
	Unique       bool              `json:"unique,omitempty"`
	DBIndex      bool              `json:"db_index,omitempty"`
	AllowUnicode bool              `json:"allow_unicode,omitempty"`
	MaxLength    int               `json:"max_length"`
	WidthField   string            `json:"width_field,omitempty"`
	HeightField  string            `json:"height_field,omitempty"`
	Decimal      *ir.DecimalSpec   `json:"decimal,omitempty"`
	Default      any               `json:"default"`
	Choices      []choiceDocument  `json:"choices,omitempty"`
	Relation     *relationDocument `json:"relation,omitempty"`
}

type choiceDocument struct {
	Value any    `json:"value"`
	Label string `json:"label"`
}

type jsonDefaultDocument struct {
	Kind ir.ScalarKind `json:"kind"`
	JSON string        `json:"json"`
}

type binaryDefaultDocument struct {
	Kind   ir.ScalarKind `json:"kind"`
	Binary string        `json:"binary"`
}

type uuidDefaultDocument struct {
	Kind ir.ScalarKind `json:"kind"`
	UUID string        `json:"uuid"`
}

type decimalDefaultDocument struct {
	Kind    ir.ScalarKind `json:"kind"`
	Decimal string        `json:"decimal"`
}

type floatDefaultDocument struct {
	Kind      ir.ScalarKind `json:"kind"`
	FloatBits string        `json:"float_bits"`
}

type durationDefaultDocument struct {
	Kind     ir.ScalarKind `json:"kind"`
	Duration string        `json:"duration"`
}

type timeDefaultDocument struct {
	Kind ir.ScalarKind `json:"kind"`
	Time string        `json:"time"`
}

type dateDefaultDocument struct {
	Kind ir.ScalarKind `json:"kind"`
	Date string        `json:"date"`
}

type datetimeDefaultDocument struct {
	Kind     ir.ScalarKind `json:"kind"`
	DateTime string        `json:"datetime"`
}

type stringDefaultDocument struct {
	Kind   ir.ScalarKind `json:"kind"`
	String string        `json:"string"`
}

type booleanDefaultDocument struct {
	Kind    ir.ScalarKind `json:"kind"`
	Boolean bool          `json:"boolean"`
}

type integerDefaultDocument struct {
	Kind    ir.ScalarKind `json:"kind"`
	Integer int64         `json:"integer"`
}

type relationDocument struct {
	Target      relationTargetDocument `json:"target"`
	Cardinality ir.RelationCardinality `json:"cardinality"`
	Reverse     reverseDocument        `json:"reverse"`
	OnDelete    ir.DeletePolicy        `json:"on_delete"`
}

type relationTargetDocument struct {
	AppLabel  string `json:"app_label"`
	ModelName string `json:"model_name"`
}

type reverseDocument struct {
	Name     string `json:"name"`
	Disabled bool   `json:"disabled"`
}

func encodeModel(model ir.Model) modelDocument {
	encoded := modelDocument{
		Name:              model.Name,
		GoName:            model.GoName,
		DBTable:           model.DBTable,
		Fields:            make([]fieldDocument, len(model.Fields)),
		UniqueConstraints: model.UniqueConstraints,
		ManyToMany:        model.ManyToMany,
	}
	for index, field := range model.Fields {
		encoded.Fields[index] = encodeField(field)
	}
	return encoded
}

func encodeField(field ir.Field) fieldDocument {
	encoded := fieldDocument{
		Name:         field.Name,
		GoName:       field.GoName,
		Column:       field.Column,
		Kind:         field.Kind,
		PrimaryKey:   field.PrimaryKey,
		Nullable:     field.Nullable,
		Blank:        field.Blank,
		NonEditable:  field.NonEditable,
		Unique:       field.Unique,
		DBIndex:      field.DBIndex,
		AllowUnicode: field.AllowUnicode,
		MaxLength:    field.MaxLength,
		WidthField:   field.WidthField,
		HeightField:  field.HeightField,
		Default:      encodeDefault(field.Default),
	}
	if field.Decimal != nil {
		copy := *field.Decimal
		encoded.Decimal = &copy
	}
	if field.Choices != nil {
		encoded.Choices = make([]choiceDocument, len(field.Choices))
		for index, choice := range field.Choices {
			encoded.Choices[index] = choiceDocument{Value: encodeDefault(&choice.Value), Label: choice.Label}
		}
	}
	if field.Relation != nil {
		encoded.Relation = &relationDocument{
			Target: relationTargetDocument{
				AppLabel:  field.Relation.Target.AppLabel,
				ModelName: field.Relation.Target.ModelName,
			},
			Cardinality: field.Relation.Cardinality,
			Reverse: reverseDocument{
				Name:     field.Relation.Reverse.Name,
				Disabled: field.Relation.Reverse.Disabled,
			},
			OnDelete: field.Relation.OnDelete,
		}
	}
	return encoded
}

func encodeDefault(value *ir.Scalar) any {
	if value == nil {
		return nil
	}
	switch value.Kind {
	case ir.ScalarJSON:
		return jsonDefaultDocument{Kind: value.Kind, JSON: value.JSON}
	case ir.ScalarBinary:
		return binaryDefaultDocument{Kind: value.Kind, Binary: value.Binary}
	case ir.ScalarUUID:
		return uuidDefaultDocument{Kind: value.Kind, UUID: value.UUID}
	case ir.ScalarDecimal:
		return decimalDefaultDocument{Kind: value.Kind, Decimal: value.Decimal}
	case ir.ScalarFloat:
		return floatDefaultDocument{Kind: value.Kind, FloatBits: value.FloatBits}
	case ir.ScalarDuration:
		return durationDefaultDocument{Kind: value.Kind, Duration: value.Duration}
	case ir.ScalarTime:
		return timeDefaultDocument{Kind: value.Kind, Time: value.Time}
	case ir.ScalarDate:
		return dateDefaultDocument{Kind: value.Kind, Date: value.Date}
	case ir.ScalarDateTime:
		return datetimeDefaultDocument{Kind: value.Kind, DateTime: value.DateTime}
	case ir.ScalarString:
		return stringDefaultDocument{Kind: value.Kind, String: value.String}
	case ir.ScalarBoolean:
		return booleanDefaultDocument{Kind: value.Kind, Boolean: value.Boolean}
	case ir.ScalarInteger:
		return integerDefaultDocument{Kind: value.Kind, Integer: value.Integer}
	default:
		// The exact normalized IR check rejects this before materialization.
		return nil
	}
}
