package definition

import (
	"reflect"

	"github.com/progresshans/godj/internal/identifiers"

	"github.com/progresshans/godj/migrations"
	"github.com/progresshans/godj/schema/ir"
)

func cloneField(field ir.Field) ir.Field {
	return field.Clone()
}

// operationValue borrows the current built-in representation. Resource checks
// reject nil and unsupported inputs before any deep copy; loaded and encoded
// snapshots contain only recognized value forms.
func operationValue(operation migrations.Operation) migrations.Operation {
	switch value := operation.(type) {
	case *migrations.SeparateDatabaseAndState:
		if value != nil {
			return *value
		}
	case *migrations.RunSQL:
		if value != nil {
			return *value
		}
	case *migrations.RunData:
		if value != nil {
			return *value
		}
	case *migrations.AddManyToMany:
		if value != nil {
			return *value
		}
	case *migrations.RemoveManyToMany:
		if value != nil {
			return *value
		}
	case *migrations.RenameManyToMany:
		if value != nil {
			return *value
		}
	case *migrations.AlterManyToMany:
		if value != nil {
			return *value
		}
	case *migrations.RenameModel:
		if value != nil {
			return *value
		}
	case *migrations.DeleteModel:
		if value != nil {
			return *value
		}
	case *migrations.CreateModel:
		if value != nil {
			return *value
		}
	case *migrations.AddField:
		if value != nil {
			return *value
		}
	case *migrations.RemoveField:
		if value != nil {
			return *value
		}
	case *migrations.AddConstraint:
		if value != nil {
			return *value
		}
	case *migrations.RemoveConstraint:
		if value != nil {
			return *value
		}
	case *migrations.RenameField:
		if value != nil {
			return *value
		}
	case *migrations.AlterField:
		if value != nil {
			return *value
		}
	}
	return operation
}

func cloneOperation(operation migrations.Operation) migrations.Operation {
	switch value := operationValue(operation).(type) {
	case migrations.SeparateDatabaseAndState:
		value.DatabaseOperations = cloneOperations(value.DatabaseOperations)
		value.StateOperations = cloneOperations(value.StateOperations)
		return value
	case migrations.RunSQL:
		return value.Clone()
	case migrations.RunData:
		value.Models = append([]ir.ModelIdentity(nil), value.Models...)
		return value
	case migrations.AddManyToMany:
		value.Field = value.Field.Clone()
		return value
	case migrations.RemoveManyToMany:
		value.Field = value.Field.Clone()
		return value
	case migrations.RenameManyToMany:
		value.Before, value.After = value.Before.Clone(), value.After.Clone()
		return value
	case migrations.AlterManyToMany:
		value.Before, value.After = value.Before.Clone(), value.After.Clone()
		return value
	case migrations.RenameModel:
		value.Before, value.After = value.Before.Clone(), value.After.Clone()
		return value
	case migrations.DeleteModel:
		value.Model = value.Model.Clone()
		return value
	case migrations.CreateModel:
		value.Model = value.Model.Clone()
		return value
	case migrations.AddField:
		value.Field = value.Field.Clone()
		return value
	case migrations.RemoveField:
		value.Field = value.Field.Clone()
		return value
	case migrations.AddConstraint:
		value.Constraint = value.Constraint.Clone()
		return value
	case migrations.RemoveConstraint:
		value.Constraint = value.Constraint.Clone()
		return value
	case migrations.RenameField:
		value.Before, value.After = value.Before.Clone(), value.After.Clone()
		return value
	case migrations.AlterField:
		value.Before, value.After = value.Before.Clone(), value.After.Clone()
		return value
	default:
		return value
	}
}

func cloneMigration(migration migrations.Migration) migrations.Migration {
	clone := migrations.Migration{
		App:          migration.App,
		Name:         migration.Name,
		Dependencies: make([]migrations.MigrationKey, len(migration.Dependencies)),
		Operations:   cloneOperations(migration.Operations),
	}
	copy(clone.Dependencies, migration.Dependencies)
	return clone
}

func cloneOperations(operations []migrations.Operation) []migrations.Operation {
	cloned := make([]migrations.Operation, len(operations))
	for index, operation := range operations {
		cloned[index] = cloneOperation(operation)
	}
	return cloned
}

func cloneMigrations(definitions []migrations.Migration) []migrations.Migration {
	clones := make([]migrations.Migration, len(definitions))
	for index, definition := range definitions {
		clones[index] = cloneMigration(definition)
	}
	return clones
}

func exactNormalized(schema ir.Schema) bool {
	normalized, err := ir.Normalize(schema)
	return err == nil && reflect.DeepEqual(normalized, schema)
}

func fullyNormalizedCreateModel(appLabel string, model ir.Model) bool {
	wrapper := ir.Schema{
		FormatVersion: ir.CurrentFormatVersion,
		AppLabel:      appLabel,
		Models:        []ir.Model{model.Clone()},
	}
	return exactNormalized(wrapper)
}

func fullyNormalizedAddField(appLabel string, field ir.Field) bool {
	if !identifiers.SQL(appLabel) || field.PrimaryKey || field.Kind == ir.FieldAuto {
		return false
	}
	normalized, err := ir.NormalizeField(field)
	return err == nil && field.Equal(normalized)
}
