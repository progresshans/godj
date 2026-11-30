package ir

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/progresshans/godj/binaryvalue"
	"github.com/progresshans/godj/calendar"
	"github.com/progresshans/godj/clock"
	"github.com/progresshans/godj/decimal"
	"github.com/progresshans/godj/duration"
	"github.com/progresshans/godj/internal/floatvalue"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/jsonvalue"
	"github.com/progresshans/godj/uuid"
	"unicode/utf8"

	"github.com/progresshans/godj/internal/identifiers"
)

type ValidationError struct {
	Path string
	Code string
	Info string
}

func (e *ValidationError) Error() string {
	if e.Info == "" {
		return fmt.Sprintf("schema %s: %s", e.Path, e.Code)
	}
	return fmt.Sprintf("schema %s: %s: %s", e.Path, e.Code, e.Info)
}

func Normalize(input Schema) (Schema, error) {
	schema := input.Clone()
	if schema.FormatVersion != CurrentFormatVersion {
		return Schema{}, validation(
			"format_version",
			"unsupported_version",
			fmt.Sprintf("got %d, want %d", schema.FormatVersion, CurrentFormatVersion),
		)
	}
	if !identifiers.SQL(schema.AppLabel) {
		return Schema{}, validation("app_label", "invalid_identifier", schema.AppLabel)
	}
	modelNames := make(map[string]struct{}, len(schema.Models))
	goNames := make(map[string]struct{}, len(schema.Models))
	tables := make(map[string]struct{}, len(schema.Models))
	for index := range schema.Models {
		modelPath := fmt.Sprintf("models[%d]", index)
		model := &schema.Models[index]
		if !identifiers.SQL(model.Name) {
			return Schema{}, validation(modelPath+".name", "invalid_identifier", model.Name)
		}
		if !identifiers.ExportedGo(model.GoName) {
			return Schema{}, validation(modelPath+".go_name", "invalid_go_identifier", model.GoName)
		}
		if model.DBTable == "" {
			model.DBTable = schema.AppLabel + "_" + model.Name
		}
		if !identifiers.SQL(model.DBTable) {
			return Schema{}, validation(modelPath+".db_table", "invalid_identifier", model.DBTable)
		}
		if duplicate(modelNames, model.Name) {
			return Schema{}, validation(modelPath+".name", "duplicate", model.Name)
		}
		if duplicate(goNames, model.GoName) {
			return Schema{}, validation(modelPath+".go_name", "duplicate", model.GoName)
		}
		if duplicate(tables, model.DBTable) {
			return Schema{}, validation(modelPath+".db_table", "duplicate", model.DBTable)
		}
		if err := normalizeModel(model, modelPath); err != nil {
			return Schema{}, err
		}
		if err := normalizeManyToMany(schema.AppLabel, model, modelPath); err != nil {
			return Schema{}, err
		}
	}
	return schema, nil
}

func normalizeModel(model *Model, path string) error {
	hasAuto := false
	for _, field := range model.Fields {
		if field.Kind == FieldAuto {
			hasAuto = true
			break
		}
	}
	if !hasAuto {
		model.Fields = append([]Field{{
			Name:       "id",
			GoName:     "ID",
			Column:     "id",
			Kind:       FieldAuto,
			PrimaryKey: true,
		}}, model.Fields...)
	}
	if len(model.Fields) == 0 {
		return validation(path+".fields", "empty", "at least the implicit primary key is required")
	}

	names := make(map[string]struct{}, len(model.Fields))
	goNames := make(map[string]struct{}, len(model.Fields))
	columns := make(map[string]struct{}, len(model.Fields))
	primaryKeys := 0
	for index := range model.Fields {
		fieldPath := fmt.Sprintf("%s.fields[%d]", path, index)
		field := &model.Fields[index]
		if field.Kind == FieldForeignKey && field.Relation != nil && field.Relation.Cardinality == RelationOneToOne {
			// A one-to-one edge owns column uniqueness regardless of whether
			// the declaration redundantly specified the Unique option.
			field.Unique = true
			if field.Relation.Reverse == (ReverseRelation{}) {
				field.Relation.Reverse.Name = model.Name
			}
		}
		if err := normalizeField(field, fieldPath); err != nil {
			return err
		}
		if duplicate(names, field.Name) {
			return validation(fieldPath+".name", "duplicate", field.Name)
		}
		if duplicate(goNames, field.GoName) {
			return validation(fieldPath+".go_name", "duplicate", field.GoName)
		}
		if duplicate(columns, field.Column) {
			return validation(fieldPath+".column", "duplicate", field.Column)
		}
		if field.PrimaryKey {
			primaryKeys++
		}
	}
	if primaryKeys != 1 {
		return validation(path+".fields", "primary_key_count", fmt.Sprintf("got %d, want 1", primaryKeys))
	}
	if _, err := imageDimensionOwners(*model, path); err != nil {
		return err
	}
	return normalizeUniqueConstraints(model, path)
}

// NormalizeField normalizes a detached scalar field without inventing a model.
// Cross-field references (including image dimensions) are validated by Normalize
// after the complete owning model is available. One-to-one reverse names must
// already be resolved by the declaring model.
func NormalizeField(input Field) (Field, error) {
	field := input.Clone()
	if err := normalizeField(&field, "field"); err != nil {
		return Field{}, err
	}
	return field, nil
}

func normalizeField(field *Field, path string) error {
	if field.Kind == FieldForeignKey && field.Relation != nil && field.Relation.Cardinality == RelationOneToOne {
		field.Unique = true
		if field.Relation.Reverse == (ReverseRelation{}) {
			return validation(path+".relation.reverse", "unresolved", "one-to-one reverse name requires the declaring model")
		}
	}
	if field.Column == "" {
		if field.Kind == FieldForeignKey {
			field.Column = field.Name + "_id"
		} else {
			field.Column = field.Name
		}
	}
	if !identifiers.SQL(field.Name) {
		return validation(path+".name", "invalid_identifier", field.Name)
	}
	if !identifiers.ExportedGo(field.GoName) {
		return validation(path+".go_name", "invalid_go_identifier", field.GoName)
	}
	if !identifiers.SQL(field.Column) {
		return validation(path+".column", "invalid_identifier", field.Column)
	}
	// A primary key owns its uniqueness without a second independent constraint.
	if field.PrimaryKey {
		field.Unique = false
	}
	return validateField(*field, path)
}

func validateField(field Field, path string) error {
	if field.Kind != FieldSlug && field.AllowUnicode {
		return validation(path+".allow_unicode", "unsupported", "Unicode slug input requires SlugField kind")
	}
	if err := validateImageField(field, path); err != nil {
		return err
	}
	if field.Kind != FieldDecimal && field.Decimal != nil {
		return validation(path+".decimal", "unsupported", "decimal arm requires DecimalField kind")
	}
	if field.Kind != FieldForeignKey && field.Relation != nil {
		return validation(path+".relation", "unsupported", "relation arm requires ForeignKey field kind")
	}
	if field.Default != nil {
		if err := validateScalar(*field.Default, path+".default"); err != nil {
			return err
		}
	}
	switch field.Kind {
	case FieldAuto:
		if !field.PrimaryKey {
			return validation(path+".primary_key", "required", "AutoField must be the primary key")
		}
		if field.Nullable {
			return validation(path+".nullable", "unsupported", "AutoField cannot be nullable")
		}
		if field.MaxLength != 0 {
			return validation(path+".max_length", "unsupported", "AutoField has no max length")
		}
		if field.Default != nil {
			return validation(path+".default", "unsupported", "AutoField default is database generated")
		}
	case FieldJSON:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "JSONField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarJSON {
			return validation(path+".default", "type_mismatch", "JSONField default must be a jsonvalue.Value")
		}
	case FieldBinary:
		if field.PrimaryKey || field.MaxLength < 0 || field.MaxLength > binaryvalue.MaxBytes {
			return validation(path, "unsupported", "BinaryField requires a supported byte input limit and cannot be a primary key")
		}
		if field.Default != nil {
			if field.Default.Kind != ScalarBinary {
				return validation(path+".default", "type_mismatch", "BinaryField default must be a binaryvalue.Value")
			}
			value, err := binaryvalue.Parse(field.Default.Binary)
			if err != nil || field.MaxLength > 0 && len(value.Data) > field.MaxLength {
				return validation(path+".default", "max_length", "BinaryField default exceeds the byte input limit")
			}
		}
	case FieldUUID:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "UUIDField cannot currently be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarUUID {
			return validation(path+".default", "type_mismatch", "UUIDField default must be a uuid.UUID")
		}
	case FieldDecimal:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "DecimalField cannot be a primary key or have a max length")
		}
		if field.Decimal == nil || !field.Decimal.Valid() {
			return validation(path+".decimal", "invalid_precision", "DecimalField requires supported max_digits and decimal_places")
		}
		if field.Default != nil {
			if field.Default.Kind != ScalarDecimal {
				return validation(path+".default", "type_mismatch", "DecimalField default must be a decimal.Decimal")
			}
			value, err := decimal.Parse(field.Default.Decimal)
			if err != nil || !value.Fits(field.Decimal.MaxDigits, field.Decimal.DecimalPlaces) {
				return validation(path+".default", "invalid_precision", "DecimalField default exceeds declared precision or scale")
			}
		}
	case FieldFloat:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "FloatField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarFloat {
			return validation(path+".default", "type_mismatch", "FloatField default must be a float64")
		}
	case FieldDuration:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "DurationField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarDuration {
			return validation(path+".default", "type_mismatch", "DurationField default must be a duration.Duration")
		}
	case FieldTime:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "TimeField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarTime {
			return validation(path+".default", "type_mismatch", "TimeField default must be a clock.Time")
		}
	case FieldDate:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "DateField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarDate {
			return validation(path+".default", "type_mismatch", "DateField default must be a calendar.Date")
		}
	case FieldDateTime:
		if field.PrimaryKey || field.MaxLength != 0 {
			return validation(path, "unsupported", "DateTimeField cannot be a primary key or have a max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarDateTime {
			return validation(path+".default", "type_mismatch", "DateTimeField default must be a time.Time")
		}
	case FieldInteger:
		if field.PrimaryKey {
			return validation(path+".primary_key", "unsupported", "only AutoField may be the primary key")
		}
		if field.MaxLength != 0 {
			return validation(path+".max_length", "unsupported", "IntegerField has no max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarInteger {
			return validation(path+".default", "type_mismatch", "IntegerField default must be an int64")
		}
	case FieldChar, FieldEmail, FieldURL, FieldSlug, FieldFile, FieldImage, FieldText:
		if field.PrimaryKey {
			return validation(path+".primary_key", "unsupported", "M1 supports only AutoField primary keys")
		}
		if (field.Kind == FieldChar || field.Kind == FieldEmail || field.Kind == FieldURL || field.Kind == FieldSlug || field.Kind.IsFile()) && field.MaxLength <= 0 {
			return validation(path+".max_length", "invalid", "CharField max length must be positive")
		}
		if field.Kind == FieldText && field.MaxLength != 0 {
			return validation(path+".max_length", "unsupported", "TextField has no storage length constraint")
		}
		if field.Default != nil {
			if field.Default.Kind != ScalarString {
				return validation(path+".default", "type_mismatch", "string field default must be a string")
			}
			if field.MaxLength > 0 && utf8.RuneCountInString(field.Default.String) > field.MaxLength {
				return validation(path+".default", "max_length", "CharField default exceeds max length")
			}
		}
	case FieldBoolean:
		if field.PrimaryKey {
			return validation(path+".primary_key", "unsupported", "M1 supports only AutoField primary keys")
		}
		if field.MaxLength != 0 {
			return validation(path+".max_length", "unsupported", "BooleanField has no max length")
		}
		if field.Default != nil && field.Default.Kind != ScalarBoolean {
			return validation(path+".default", "type_mismatch", "BooleanField default must be a boolean")
		}
	case FieldForeignKey:
		if field.PrimaryKey {
			return validation(path+".primary_key", "unsupported", "ForeignKey cannot be the primary key")
		}
		if field.MaxLength != 0 {
			return validation(path+".max_length", "unsupported", "ForeignKey has no max length")
		}
		if field.Default != nil {
			return validation(path+".default", "unsupported", "ForeignKey defaults are not supported")
		}
		if field.Relation == nil {
			return validation(path+".relation", "required", "ForeignKey requires relation metadata")
		}
		if err := validateForeignKeyRelation(*field.Relation, field.Nullable, path+".relation"); err != nil {
			return err
		}
	default:
		return validation(path+".kind", "unsupported_field_kind", string(field.Kind))
	}
	return validateChoices(field, path+".choices")
}

func validateForeignKeyRelation(relation ForeignKeyRelation, nullable bool, path string) error {
	if !identifiers.SQL(relation.Target.AppLabel) {
		return validation(path+".target.app_label", "invalid_identifier", relation.Target.AppLabel)
	}
	if !identifiers.SQL(relation.Target.ModelName) {
		return validation(path+".target.model_name", "invalid_identifier", relation.Target.ModelName)
	}
	if !relation.Cardinality.SingleValued() {
		return validation(path+".cardinality", "unsupported", string(relation.Cardinality))
	}
	if relation.Reverse.Disabled == (relation.Reverse.Name != "") {
		return validation(path+".reverse", "invalid", "exactly one of name or disabled must be set")
	}
	if relation.Reverse.Name != "" && !identifiers.SQL(relation.Reverse.Name) {
		return validation(path+".reverse.name", "invalid_identifier", relation.Reverse.Name)
	}
	switch relation.OnDelete {
	case DeleteProtect, DeleteCascade:
	case DeleteSetNull:
		if !nullable {
			return validation(path+".on_delete", "invalid_nullability", "set_null requires a nullable ForeignKey")
		}
	default:
		return validation(path+".on_delete", "unsupported", string(relation.OnDelete))
	}
	return nil
}

// Validate checks the active scalar payload and its canonical representation.
func (value Scalar) Validate() error {
	return validateScalar(value, "scalar")
}

func validateScalar(value Scalar, path string) error {
	if value.Kind != ScalarBinary && value.Binary != "" {
		return validation(path, "invalid_scalar", "non-binary scalar carries a binary payload")
	}
	if value.Kind != ScalarJSON && value.JSON != "" {
		return validation(path, "invalid_scalar", "non-JSON scalar carries a JSON payload")
	}
	if value.Kind != ScalarUUID && value.UUID != "" {
		return validation(path, "invalid_scalar", "non-UUID scalar carries a UUID payload")
	}
	if value.Kind != ScalarDecimal && value.Decimal != "" {
		return validation(path, "invalid_scalar", "non-decimal scalar carries a decimal payload")
	}
	if value.Kind != ScalarFloat && value.FloatBits != "" {
		return validation(path, "invalid_scalar", "non-float scalar carries a float payload")
	}
	switch value.Kind {
	case ScalarBinary:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "binary scalar carries another scalar payload")
		}
		parsed, err := binaryvalue.Parse(value.Binary)
		if err != nil || parsed.Base64() != value.Binary {
			return validation(path, "invalid_binary", "binary scalar must use canonical bounded base64")
		}
	case ScalarJSON:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "JSON scalar carries another scalar payload")
		}
		parsed, err := jsonvalue.Parse([]byte(value.JSON))
		if err != nil || parsed.Text != value.JSON {
			return validation(path, "invalid_json", "JSON scalar must use a canonical bounded document")
		}
	case ScalarUUID:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "UUID scalar carries another scalar payload")
		}
		parsed, err := uuid.Parse(value.UUID)
		if err != nil || parsed.String() != value.UUID {
			return validation(path, "invalid_uuid", "UUID scalar must use canonical lowercase hyphenated text")
		}
	case ScalarDecimal:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "decimal scalar carries another scalar payload")
		}
		parsed, err := decimal.Parse(value.Decimal)
		if err != nil || parsed.String() != value.Decimal {
			return validation(path, "invalid_decimal", "decimal scalar must use canonical finite model text")
		}
	case ScalarFloat:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "float scalar carries another scalar payload")
		}
		if _, err := floatvalue.FromBits(value.FloatBits); err != nil {
			return validation(path, "invalid_float", "float scalar must use canonical binary64 bits")
		}
	case ScalarString:
		if !utf8.ValidString(value.String) {
			return validation(path, "invalid_utf8", "string scalar must contain valid UTF-8")
		}
		if value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "string scalar carries another scalar payload")
		}
	case ScalarBoolean:
		if value.String != "" || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "boolean scalar carries another scalar payload")
		}
	case ScalarDuration:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Time != "" {
			return validation(path, "invalid_scalar", "duration scalar carries another scalar payload")
		}
		if _, err := duration.Parse(value.Duration); err != nil {
			return validation(path, "invalid_duration", "duration scalar must be a canonical normalized duration")
		}
	case ScalarTime:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Date != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "time scalar carries another scalar payload")
		}
		if _, err := clock.Parse(value.Time); err != nil {
			return validation(path, "invalid_time", "time scalar must be a canonical microsecond clock time")
		}
	case ScalarDate:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.DateTime != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "date scalar carries another scalar payload")
		}
		if _, err := calendar.Parse(value.Date); err != nil {
			return validation(path, "invalid_date", "date scalar must be a canonical Gregorian date")
		}
	case ScalarDateTime:
		if value.String != "" || value.Boolean || value.Integer != 0 || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "datetime scalar carries another scalar payload")
		}
		if _, err := temporal.ParseCanonical(value.DateTime); err != nil {
			return validation(path, "invalid_datetime", "datetime scalar must be canonical UTC microseconds")
		}
	case ScalarInteger:
		if value.String != "" || value.Boolean || value.DateTime != "" || value.Date != "" || value.Time != "" || value.Duration != "" {
			return validation(path, "invalid_scalar", "integer scalar carries another scalar payload")
		}
	default:
		return validation(path+".kind", "unsupported_scalar_kind", string(value.Kind))
	}
	return nil
}

func CanonicalJSON(input Schema) ([]byte, error) {
	normalized, err := Normalize(input)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(normalized)
}

func canonicalJSON(normalized Schema) ([]byte, error) {
	data, err := json.Marshal(normalized)
	if err != nil {
		return nil, fmt.Errorf("marshal normalized schema: %w", err)
	}
	return append(data, '\n'), nil
}

func Hash(input Schema) (string, error) {
	_, hash, err := NormalizeAndHash(input)
	return hash, err
}

// NormalizeAndHash returns a caller-owned normalized schema and the SHA-256 of
// its canonical JSON, including the trailing newline. It normalizes only once
// and returns zero values on failure. The hash describes the returned snapshot;
// callers that modify that schema must compute a new hash.
func NormalizeAndHash(input Schema) (Schema, string, error) {
	normalized, err := Normalize(input)
	if err != nil {
		return Schema{}, "", err
	}
	canonical, err := canonicalJSON(normalized)
	if err != nil {
		return Schema{}, "", err
	}
	sum := sha256.Sum256(canonical)
	return normalized, hex.EncodeToString(sum[:]), nil
}

func validation(path, code, info string) error {
	return &ValidationError{Path: path, Code: code, Info: info}
}

func duplicate(seen map[string]struct{}, value string) bool {
	if _, exists := seen[value]; exists {
		return true
	}
	seen[value] = struct{}{}
	return false
}
