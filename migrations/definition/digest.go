package definition

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"unicode/utf8"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/schema/ir"
)

const digestDomain = "godj:migration-definition-set:v1"

const historyDigestDomain = "godj:migration-history:v1\x00"

type definitionDigestNode struct {
	parents  []migrations.MigrationKey
	payload  [sha256.Size]byte
	history  []byte
	visiting bool
}

// The set and node hashes share exactly one canonical encoding. Each node
// binds its own payload and its parents' history hashes in dependency-key
// order. Shared ancestors are computed once even when branches merge.
func definitionDigests(definitions []migrations.Migration) (string, map[migrations.MigrationKey]string, error) {
	// Load has validated the graph and sorted definitions by migration key.
	nodes := make(map[migrations.MigrationKey]*definitionDigestNode, len(definitions))
	setHash := sha256.New()
	setHash.Write([]byte(`{"definitions":[`))
	var body []byte
	for index, current := range definitions {
		current.Dependencies = slices.Clone(current.Dependencies)
		sort.Slice(current.Dependencies, func(i, j int) bool {
			left, right := current.Dependencies[i], current.Dependencies[j]
			if left.App != right.App {
				return left.App < right.App
			}
			return left.Name < right.Name
		})
		var err error
		body, err = appendCanonicalMigration(body[:0], current)
		if err != nil {
			return "", nil, err
		}
		if index > 0 {
			setHash.Write([]byte{','})
		}
		setHash.Write(body)
		nodes[current.Key()] = &definitionDigestNode{parents: current.Dependencies, payload: sha256.Sum256(body)}
	}
	setHash.Write([]byte(`],"domain":"` + digestDomain + `","format_version":1}`))
	bindings := make(map[migrations.MigrationKey]string, len(nodes))
	for _, definition := range definitions {
		key := definition.Key()
		history, err := bindDefinitionHistory(key, nodes)
		if err != nil {
			return "", nil, err
		}
		bindings[key] = "sha256:" + hex.EncodeToString(history)
	}
	return "sha256:" + hex.EncodeToString(setHash.Sum(nil)), bindings, nil
}

func bindDefinitionHistory(key migrations.MigrationKey, nodes map[migrations.MigrationKey]*definitionDigestNode) ([]byte, error) {
	node := nodes[key]
	if node == nil || node.visiting {
		return nil, fmt.Errorf("cannot bind unvalidated migration dependency %s.%s", key.App, key.Name)
	}
	if node.history != nil {
		return node.history, nil
	}
	node.visiting = true
	h := sha256.New()
	h.Write([]byte(historyDigestDomain))
	h.Write(node.payload[:])
	for _, parent := range node.parents {
		binding, err := bindDefinitionHistory(parent, nodes)
		if err != nil {
			return nil, err
		}
		h.Write(binding)
	}
	node.history = h.Sum(nil)
	node.visiting = false
	return node.history, nil
}

func appendCanonicalMigration(output []byte, current migrations.Migration) ([]byte, error) {
	output = append(output, `{"app":`...)
	var err error
	output, err = appendCanonicalString(output, current.App)
	if err != nil {
		return nil, err
	}
	output = append(output, `,"dependencies":[`...)
	for dependencyIndex, dependency := range current.Dependencies {
		if dependencyIndex != 0 {
			output = append(output, ',')
		}
		output = append(output, `{"app":`...)
		output, err = appendCanonicalString(output, dependency.App)
		if err != nil {
			return nil, err
		}
		output = append(output, `,"name":`...)
		output, err = appendCanonicalString(output, dependency.Name)
		if err != nil {
			return nil, err
		}
		output = append(output, '}')
	}
	output = append(output, `],"name":`...)
	output, err = appendCanonicalString(output, current.Name)
	if err != nil {
		return nil, err
	}
	output, err = appendCanonicalOperations(append(output, `,"operations":`...), current.Operations)
	if err != nil {
		return nil, err
	}
	return append(output, '}'), nil
}

func appendCanonicalOperation(output []byte, operation migrations.Operation) ([]byte, error) {
	switch value := operation.(type) {
	case migrations.SeparateDatabaseAndState:
		out, err := appendCanonicalString(append(output, `{"app_label":`...), value.AppLabel)
		if err != nil {
			return nil, err
		}
		out, err = appendCanonicalOperations(append(out, `,"database_operations":`...), value.DatabaseOperations)
		if err != nil {
			return nil, err
		}
		out, err = appendCanonicalOperations(append(out, `,"kind":"separate_database_and_state","state_operations":`...), value.StateOperations)
		return append(out, '}'), err
	case migrations.RunSQL:
		return appendCanonicalRunSQL(output, value)
	case migrations.RunData:
		return appendCanonicalData(output, value)
	case migrations.AddManyToMany, migrations.RemoveManyToMany, migrations.RenameManyToMany, migrations.AlterManyToMany:
		return appendCanonicalManyOperation(output, operation)
	case migrations.CreateModel:
		return appendCanonicalModelOperation(output, "create_model", value.AppLabel, value.Model, "")
	case migrations.RenameModel:
		output, err := appendCanonicalModel(append(output, `{"after":`...), value.After)
		if err != nil {
			return nil, err
		}
		output, err = appendCanonicalString(append(output, `,"app_label":`...), value.AppLabel)
		if err != nil {
			return nil, err
		}
		output, err = appendCanonicalModel(append(output, `,"before":`...), value.Before)
		if err != nil {
			return nil, err
		}
		return append(output, `,"kind":"rename_model"}`...), nil
	case migrations.DeleteModel:
		return appendCanonicalModelOperation(output, "delete_model", value.AppLabel, value.Model, value.BeforeModel)
	case migrations.AddField:
		return appendCanonicalFieldOperation(output, "add_field", value.AppLabel, value.ModelName, value.Field, value.BeforeField)
	case migrations.RemoveField:
		return appendCanonicalFieldOperation(output, "remove_field", value.AppLabel, value.ModelName, value.Field, value.BeforeField)
	case migrations.AddConstraint:
		return appendCanonicalConstraintOperation(output, "add_constraint", value.AppLabel, value.ModelName, value.Constraint)
	case migrations.RemoveConstraint:
		return appendCanonicalConstraintOperation(output, "remove_constraint", value.AppLabel, value.ModelName, value.Constraint)
	case migrations.RenameField:
		return appendCanonicalFieldTransition(output, "rename_field", migrations.AlterField(value))
	case migrations.AlterField:
		return appendCanonicalFieldTransition(output, "alter_field", value)
	default:
		return nil, fmt.Errorf("unsupported canonical operation %T", operation)
	}
}

func appendCanonicalModelOperation(output []byte, kind, app string, model ir.Model, before string) ([]byte, error) {
	output = append(output, `{"app_label":`...)
	var err error
	output, err = appendCanonicalString(output, app)
	if err != nil {
		return nil, err
	}
	if before != "" {
		output = append(output, `,"before_model":`...)
		output, err = appendCanonicalString(output, before)
		if err != nil {
			return nil, err
		}
	}
	output = append(output, `,"kind":`...)
	output, err = appendCanonicalString(output, kind)
	if err != nil {
		return nil, err
	}
	output = append(output, `,"model":`...)
	output, err = appendCanonicalModel(output, model)
	if err != nil {
		return nil, err
	}
	return append(output, '}'), nil
}

func appendCanonicalFieldOperation(output []byte, kind, app, model string, field ir.Field, before string) ([]byte, error) {
	output = append(output, `{"app_label":`...)
	var err error
	output, err = appendCanonicalString(output, app)
	if err != nil {
		return nil, err
	}
	if before != "" {
		output = append(output, `,"before_field":`...)
		output, err = appendCanonicalString(output, before)
		if err != nil {
			return nil, err
		}
	}
	output = append(output, `,"field":`...)
	output, err = appendCanonicalField(output, field)
	if err != nil {
		return nil, err
	}
	output = append(output, `,"kind":`...)
	output, err = appendCanonicalString(output, kind)
	if err != nil {
		return nil, err
	}
	output = append(output, `,"model_name":`...)
	output, err = appendCanonicalString(output, model)
	if err != nil {
		return nil, err
	}
	return append(output, '}'), nil
}

func appendCanonicalModel(output []byte, model ir.Model) ([]byte, error) {
	output = append(output, `{"db_table":`...)
	var err error
	output, err = appendCanonicalString(output, model.DBTable)
	if err != nil {
		return nil, err
	}
	output = append(output, `,"fields":[`...)
	for index, field := range model.Fields {
		if index != 0 {
			output = append(output, ',')
		}
		output, err = appendCanonicalField(output, field)
		if err != nil {
			return nil, err
		}
	}
	output = append(output, `],"go_name":`...)
	output, err = appendCanonicalString(output, model.GoName)
	if err != nil {
		return nil, err
	}
	if len(model.ManyToMany) != 0 {
		output = append(output, `,"many_to_many":[`...)
		for index, field := range model.ManyToMany {
			if index != 0 {
				output = append(output, ',')
			}
			output, err = appendCanonicalManyObject(output, canonicalManyField(field))
			if err != nil {
				return nil, err
			}
		}
		output = append(output, ']')
	}
	output = append(output, `,"name":`...)
	output, err = appendCanonicalString(output, model.Name)
	if err != nil {
		return nil, err
	}
	if len(model.UniqueConstraints) != 0 {
		output = append(output, `,"unique_constraints":[`...)
		for index, constraint := range model.UniqueConstraints {
			if index != 0 {
				output = append(output, ',')
			}
			output, err = appendCanonicalUniqueConstraint(output, constraint)
			if err != nil {
				return nil, err
			}
		}
		output = append(output, ']')
	}
	return append(output, '}'), nil
}

func appendCanonicalScalar(output []byte, value ir.Scalar) ([]byte, error) {
	var err error
	switch value.Kind {
	case ir.ScalarJSON:
		output = append(output, `{"json":`...)
		output, err = appendCanonicalString(output, value.JSON)
		output = append(output, `,"kind":"json"}`...)
	case ir.ScalarBinary:
		output = append(output, `{"binary":`...)
		output, err = appendCanonicalString(output, value.Binary)
		output = append(output, `,"kind":"binary"}`...)
	case ir.ScalarUUID:
		output = append(output, `{"kind":"uuid","uuid":`...)
		output, err = appendCanonicalString(output, value.UUID)
		output = append(output, '}')
	case ir.ScalarDecimal:
		output = append(output, `{"decimal":`...)
		output, err = appendCanonicalString(output, value.Decimal)
		output = append(output, `,"kind":"decimal"}`...)
	case ir.ScalarFloat:
		output = append(output, `{"kind":"float","float_bits":`...)
		output, err = appendCanonicalString(output, value.FloatBits)
		output = append(output, '}')
	case ir.ScalarDuration:
		output = append(output, `{"kind":"duration","duration":`...)
		output, err = appendCanonicalString(output, value.Duration)
		output = append(output, '}')
	case ir.ScalarTime:
		output = append(output, `{"kind":"time","time":`...)
		output, err = appendCanonicalString(output, value.Time)
		output = append(output, '}')
	case ir.ScalarDate:
		output = append(output, `{"date":`...)
		output, err = appendCanonicalString(output, value.Date)
		output = append(output, `,"kind":"date"}`...)
	case ir.ScalarDateTime:
		output = append(output, `{"datetime":`...)
		output, err = appendCanonicalString(output, value.DateTime)
		output = append(output, `,"kind":"datetime"}`...)
	case ir.ScalarString:
		output = append(output, `{"kind":"string","string":`...)
		output, err = appendCanonicalString(output, value.String)
		output = append(output, '}')
	case ir.ScalarBoolean:
		output = append(output, `{"boolean":`...)
		output = strconv.AppendBool(output, value.Boolean)
		output = append(output, `,"kind":"boolean"}`...)
	case ir.ScalarInteger:
		output = append(output, `{"integer":`...)
		output = strconv.AppendInt(output, value.Integer, 10)
		output = append(output, `,"kind":"integer"}`...)
	default:
		return nil, fmt.Errorf("unsupported canonical scalar %q", value.Kind)
	}
	if err != nil {
		return nil, err
	}
	return output, nil
}

func appendCanonicalField(output []byte, field ir.Field) ([]byte, error) {
	var err error
	output = append(output, '{')
	if field.AllowUnicode {
		output = append(output, `"allow_unicode":true,`...)
	}
	if field.Blank {
		output = append(output, `"blank":true,`...)
	}
	if len(field.Choices) > 0 {
		output = append(output, `"choices":[`...)
		for index, choice := range field.Choices {
			if index > 0 {
				output = append(output, ',')
			}
			output = append(output, `{"label":`...)
			output, err = appendCanonicalString(output, choice.Label)
			if err != nil {
				return nil, err
			}
			output = append(output, `,"value":`...)
			output, err = appendCanonicalScalar(output, choice.Value)
			if err != nil {
				return nil, err
			}
			output = append(output, '}')
		}
		output = append(output, `],`...)
	}
	output = append(output, `"column":`...)
	output, err = appendCanonicalString(output, field.Column)
	if err != nil {
		return nil, err
	}
	if field.DBIndex {
		output = append(output, `,"db_index":true`...)
	}
	if field.Decimal != nil {
		output = append(output, `,"decimal":{"decimal_places":`...)
		output = strconv.AppendInt(output, int64(field.Decimal.DecimalPlaces), 10)
		output = append(output, `,"max_digits":`...)
		output = strconv.AppendInt(output, int64(field.Decimal.MaxDigits), 10)
		output = append(output, '}')
	}
	output = append(output, `,"default":`...)
	if field.Default == nil {
		output = append(output, "null"...)
	} else {
		output, err = appendCanonicalScalar(output, *field.Default)
		if err != nil {
			return nil, err
		}
	}
	output = append(output, `,"go_name":`...)
	output, err = appendCanonicalString(output, field.GoName)
	if err != nil {
		return nil, err
	}
	if field.HeightField != "" {
		output = append(output, `,"height_field":`...)
		output, err = appendCanonicalString(output, field.HeightField)
		if err != nil {
			return nil, err
		}
	}
	output = append(output, `,"kind":`...)
	output, err = appendCanonicalString(output, string(field.Kind))
	if err != nil {
		return nil, err
	}
	output = append(output, `,"max_length":`...)
	output = strconv.AppendInt(output, int64(field.MaxLength), 10)
	output = append(output, `,"name":`...)
	output, err = appendCanonicalString(output, field.Name)
	if err != nil {
		return nil, err
	}
	if field.NonEditable {
		output = append(output, `,"non_editable":true`...)
	}
	output = append(output, `,"nullable":`...)
	output = strconv.AppendBool(output, field.Nullable)
	output = append(output, `,"primary_key":`...)
	output = strconv.AppendBool(output, field.PrimaryKey)
	if field.Relation != nil {
		output = append(output, `,"relation":{"cardinality":`...)
		output, err = appendCanonicalString(output, string(field.Relation.Cardinality))
		if err != nil {
			return nil, err
		}
		output = append(output, `,"on_delete":`...)
		output, err = appendCanonicalString(output, string(field.Relation.OnDelete))
		if err != nil {
			return nil, err
		}
		output = append(output, `,"reverse":{"disabled":`...)
		output = strconv.AppendBool(output, field.Relation.Reverse.Disabled)
		output = append(output, `,"name":`...)
		output, err = appendCanonicalString(output, field.Relation.Reverse.Name)
		if err != nil {
			return nil, err
		}
		output = append(output, `},"target":{"app_label":`...)
		output, err = appendCanonicalString(output, field.Relation.Target.AppLabel)
		if err != nil {
			return nil, err
		}
		output = append(output, `,"model_name":`...)
		output, err = appendCanonicalString(output, field.Relation.Target.ModelName)
		if err != nil {
			return nil, err
		}
		output = append(output, `}}`...)
	}
	if field.Unique {
		output = append(output, `,"unique":true`...)
	}
	if field.WidthField != "" {
		output = append(output, `,"width_field":`...)
		output, err = appendCanonicalString(output, field.WidthField)
		if err != nil {
			return nil, err
		}
	}
	return append(output, '}'), nil
}

// appendCanonicalString implements the string subset required by the v1
// canonical document. In particular it does not apply HTML or JavaScript
// escaping to <, >, &, U+2028, or U+2029.
func appendCanonicalString(output []byte, value string) ([]byte, error) {
	if !utf8.ValidString(value) {
		return nil, errors.New("canonical string is not valid UTF-8")
	}
	const hexadecimal = "0123456789abcdef"
	output = append(output, '"')
	for len(value) != 0 {
		current, size := utf8.DecodeRuneInString(value)
		switch current {
		case '"':
			output = append(output, '\\', '"')
		case '\\':
			output = append(output, '\\', '\\')
		case '\b':
			output = append(output, '\\', 'b')
		case '\t':
			output = append(output, '\\', 't')
		case '\n':
			output = append(output, '\\', 'n')
		case '\f':
			output = append(output, '\\', 'f')
		case '\r':
			output = append(output, '\\', 'r')
		default:
			if current < 0x20 {
				output = append(output, '\\', 'u', '0', '0', hexadecimal[byte(current)>>4], hexadecimal[byte(current)&0x0f])
			} else {
				output = append(output, value[:size]...)
			}
		}
		value = value[size:]
	}
	return append(output, '"'), nil
}
