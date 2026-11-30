// Package migrationgraph owns bounded historical model graphs and migration
// intent metadata. It depends only on Schema IR and performs no database I/O.
package migrationgraph

import (
	"fmt"
	"slices"

	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/schema/ir"
)

// MigrationOperationKind identifies one operation in the complete
// migration-step intent supplied to a relation-aware backend or pure SQL
// renderer.
type MigrationOperationKind uint8

const (
	MigrationCreateModel MigrationOperationKind = iota + 1
	MigrationDeleteModel
	MigrationAddField
	MigrationRemoveField
	MigrationAlterField
	MigrationAddConstraint
	MigrationRemoveConstraint
	MigrationAlterManyToMany
	MigrationRunData
	MigrationRenameField
	MigrationRenameModel
	MigrationRunSQL
)

// MigrationIntent carries a complete, ordered migration step. Scalar
// operations use the same shape with an empty Targets slice. Mutation
// backends and pure SQL renderers consume detached copies of the same intent.
type MigrationIntent struct {
	Operations []MigrationOperation
	// FinalCatalog carries changes a separated group declares to previously
	// observed models, including fixed-table aliases used later in the step.
	FinalCatalog []CatalogChange `json:",omitempty"`
}

// CatalogChange binds a previously observed model to the boundary after one
// operation in execution order. A state-only alias keeps all physical tables.
type CatalogChange struct {
	AfterOperation int
	StateOnly      bool `json:",omitempty"`
	ModelChange
}

func CloneCatalogChanges(changes []CatalogChange) []CatalogChange {
	result := slices.Clone(changes)
	for i, change := range result {
		result[i].ModelChange = ModelChange{Before: change.Before.Clone(), After: change.After.Clone()}
	}
	return result
}

// ChargeFinalCatalog counts caller-supplied catalog snapshots in the same
// aggregate bound as the operations before any backend detaches the intent.
func (intent MigrationIntent) ChargeFinalCatalog(budget *irresource.Budget) error {
	if len(intent.FinalCatalog) > migrationGraphMaxModels {
		return fmt.Errorf("migration final catalog exceeds its model limit")
	}
	if err := budget.ConsumeNodes("final_catalog", len(intent.FinalCatalog)); err != nil {
		return err
	}
	for _, change := range intent.FinalCatalog {
		if err := budget.ScanModel("final_catalog.before", change.Before); err != nil {
			return err
		}
		if err := budget.ScanModel("final_catalog.after", change.After); err != nil {
			return err
		}
	}
	return nil
}

// MigrationOperation carries the exact before/after model snapshots
// and relation targets for one operation in a migration step.
type MigrationOperation struct {
	OperationIndex int
	Kind           MigrationOperationKind
	Before         ir.Model
	After          ir.Model
	Targets        []MigrationTarget
	// For RunData, RelatedModels is the entire historical row-access scope.
	// For schema operations it seals transitive vertices that are neither the source nor
	// a direct target. It is unique and ordered by app/model identity. Targets
	// always contains every source FK in field order, including retained FKs.
	RelatedModels []MigrationModel
	// Statements carries the ordered SQL for this direction only.
	Statements []migrationsql.Statement `json:",omitempty"`
	// SeparatedSQL marks SQL from a SeparateDatabaseAndState database list.
	// The next typed operation must see the catalog produced by this list.
	SeparatedSQL bool `json:",omitempty"`
}

// MigrationTarget binds a source ForeignKey field to the exact target
// model and historical target key used by the migration step.
type MigrationTarget struct {
	SourceField ir.Field
	TargetModel ir.Model
	TargetKey   ir.Field
}

// Clone returns a detached execution-intent snapshot. Nil and empty slices
// remain distinct because the intent validators use nil as a missing value.
func (intent MigrationIntent) Clone() MigrationIntent {
	clone := MigrationIntent{FinalCatalog: CloneCatalogChanges(intent.FinalCatalog)}
	if intent.Operations == nil {
		return clone
	}
	clone.Operations = make([]MigrationOperation, len(intent.Operations))
	for index, operation := range intent.Operations {
		operation.Before = cloneIntentModel(operation.Before)
		operation.After = cloneIntentModel(operation.After)
		operation.Targets = CloneMigrationTargets(operation.Targets)
		operation.RelatedModels = CloneMigrationModels(operation.RelatedModels)
		operation.Statements = migrationsql.Clone(operation.Statements)
		clone.Operations[index] = operation
	}
	return clone
}

func CloneMigrationModels(models []MigrationModel) []MigrationModel {
	if models == nil {
		return nil
	}
	cloned := make([]MigrationModel, len(models))
	for index, model := range models {
		cloned[index] = MigrationModel{AppLabel: model.AppLabel, Model: cloneIntentModel(model.Model)}
	}
	return cloned
}

func CloneMigrationTargets(targets []MigrationTarget) []MigrationTarget {
	if targets == nil {
		return nil
	}
	cloned := make([]MigrationTarget, len(targets))
	for index, target := range targets {
		cloned[index] = MigrationTarget{
			SourceField: target.SourceField.Clone(),
			TargetModel: cloneIntentModel(target.TargetModel),
			TargetKey:   target.TargetKey.Clone(),
		}
	}
	return cloned
}

func cloneIntentModel(model ir.Model) ir.Model {
	return model.Clone()
}
