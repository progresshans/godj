package admin

import (
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/internal/floatvalue"
	"github.com/progresshans/godj/internal/temporal"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema/ir"
)

// ModelProjector owns a resolved field allowlist and typed scalar reader.
// Row projection never discovers fields or rebuilds the metadata index.
type ModelProjector[M any] struct {
	fields      []ir.Field
	fieldByName map[string]ir.Field
	read        func(M, ir.Field) (query.Value, bool)
}

func NewModelProjector[M any](model ir.Model, read func(M, ir.Field) (query.Value, bool), names ...string) (ModelProjector[M], error) {
	if read == nil || len(names) == 0 {
		return ModelProjector[M]{}, &ConfigError{Path: "snapshot.fields", Code: "missing"}
	}
	byName := make(map[string]ir.Field, len(model.Fields))
	for _, field := range model.Fields {
		if _, duplicate := byName[field.Name]; duplicate {
			return ModelProjector[M]{}, &ConfigError{Path: "snapshot.fields", Code: "duplicate"}
		}
		byName[field.Name] = field
	}
	selectedByName := make(map[string]ir.Field, len(names))
	selected := make([]ir.Field, 0, len(names))
	for _, name := range names {
		field, found := byName[name]
		if !found {
			return ModelProjector[M]{}, &ConfigError{Path: "snapshot." + name, Code: "unknown_field"}
		}
		if _, duplicate := selectedByName[name]; duplicate {
			return ModelProjector[M]{}, &ConfigError{Path: "snapshot." + name, Code: "duplicate"}
		}
		owned := field.Clone()
		selected = append(selected, owned)
		selectedByName[name] = owned
	}
	return ModelProjector[M]{fields: selected, fieldByName: selectedByName, read: read}, nil
}

// Project returns a validated snapshot without retaining the model. The reader
// receives a detached field and cannot mutate the prepared allowlist.
func (projector ModelProjector[M]) Project(value M, id int64, label string) (Object, error) {
	if projector.read == nil {
		return Object{}, &ConfigError{Path: "snapshot.fields", Code: "missing"}
	}
	values := make(map[string]forms.Value, len(projector.fields))
	for _, field := range projector.fields {
		name := field.Name
		scalar, found := projector.read(value, field.Clone())
		if !found {
			return Object{}, &ConfigError{Path: "snapshot." + name, Code: "missing_value"}
		}
		if (field.Kind == ir.FieldFloat && scalar.Kind() != query.ValueFloat || field.Kind == ir.FieldDecimal && scalar.Kind() != query.ValueDecimal || field.Kind == ir.FieldBinary && scalar.Kind() != query.ValueBinary || field.Kind == ir.FieldUUID && scalar.Kind() != query.ValueUUID || field.Kind == ir.FieldJSON && scalar.Kind() != query.ValueJSON) && !scalar.IsNull() {
			return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
		}
		var converted forms.Value
		switch scalar.Kind() {
		case query.ValueNull:
			converted = forms.Null()
		case query.ValueString:
			text, _ := scalar.String()
			converted = forms.String(text)
		case query.ValueBoolean:
			boolean, _ := scalar.Boolean()
			converted = forms.Boolean(boolean)
		case query.ValueJSON:
			document, ok := scalar.JSON()
			if !ok {
				return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
			}
			converted = forms.String(document.Text)
		case query.ValueBinary:
			data, ok := scalar.Binary()
			if !ok {
				return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
			}
			converted = forms.String(data.Base64())
		case query.ValueUUID:
			identifier, _ := scalar.UUID()
			converted = forms.String(identifier.String())
		case query.ValueDecimal:
			number, _ := scalar.Decimal()
			if field.Decimal == nil || !number.Fits(field.Decimal.MaxDigits, field.Decimal.DecimalPlaces) {
				return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
			}
			text, err := number.Fixed(field.Decimal.DecimalPlaces)
			if err != nil {
				return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
			}
			converted = forms.String(text)
		case query.ValueFloat:
			number, _ := scalar.Float()
			text, err := floatvalue.JSON(number)
			if err != nil {
				return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
			}
			converted = forms.String(text)
		case query.ValueDuration:
			instant, _ := scalar.Duration()
			converted = forms.String(instant.String())
		case query.ValueTime:
			instant, _ := scalar.Time()
			converted = forms.String(instant.String())
		case query.ValueDate:
			instant, _ := scalar.Date()
			converted = forms.String(instant.String())
		case query.ValueDateTime:
			instant, _ := scalar.DateTime()
			converted = forms.String(temporal.Format(instant))
		case query.ValueInteger:
			integer, _ := scalar.Integer()
			converted = forms.Integer(integer)
		default:
			return Object{}, &ConfigError{Path: "snapshot." + name, Code: "invalid_value"}
		}
		values[name] = converted
	}
	object, err := NewObject(id, label, values)
	if err != nil {
		return Object{}, err
	}
	if err := validateObject(object, projector.fieldByName, nil); err != nil {
		return Object{}, err
	}
	return object, nil
}
