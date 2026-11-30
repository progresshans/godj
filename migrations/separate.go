package migrations

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/progresshans/godj/internal/identifiers"
	"github.com/progresshans/godj/migrations/backend"
)

// SeparateDatabaseAndState executes DatabaseOperations on the migration
// transaction and publishes only StateOperations to subsequent migrations.
// Either list may be empty. Both lists are owned by the same application.
type SeparateDatabaseAndState struct {
	AppLabel           string
	DatabaseOperations []Operation
	StateOperations    []Operation
}

func (SeparateDatabaseAndState) operation()     {}
func (SeparateDatabaseAndState) Kind() string   { return "SeparateDatabaseAndState" }
func (op SeparateDatabaseAndState) App() string { return op.AppLabel }

func (op SeparateDatabaseAndState) stateMembers() []Operation    { return op.StateOperations }
func (op SeparateDatabaseAndState) databaseMembers() []Operation { return op.DatabaseOperations }

func (migration Migration) hasSeparatedOperations() bool {
	return slices.ContainsFunc(migration.Operations, func(op Operation) bool {
		_, separated := operationValue(op).(SeparateDatabaseAndState)
		return separated
	})
}

// visitSeparatedLeaves walks one declared side. The caller has checked shape
// and resource bounds before publishing or traversing the definition.
func visitSeparatedLeaves(operation Operation, members func(SeparateDatabaseAndState) []Operation, direction Direction, visit func(Operation) bool) bool {
	operation = operationValue(operation)
	group, ok := operation.(SeparateDatabaseAndState)
	if !ok {
		return visit(operation)
	}
	children := members(group)
	for _, i := range operationIndices(len(children), direction) {
		if !visitSeparatedLeaves(children[i], members, direction, visit) {
			return false
		}
	}
	return true
}

// Model lifetimes and relation chronology use the ordered state declarations.
// Keep an authored index for each projected leaf so errors still address the source.
func separatedStateDefinitions(definitions map[MigrationKey]Migration) (map[MigrationKey]Migration, map[MigrationKey][]int) {
	projected := definitions
	var indices map[MigrationKey][]int
	for key, migration := range definitions {
		if !migration.hasSeparatedOperations() {
			continue
		}
		if indices == nil {
			projected = maps.Clone(definitions)
			indices = make(map[MigrationKey][]int)
		}
		state := migration
		state.Operations = nil
		var owners []int
		for i, op := range migration.Operations {
			visitSeparatedLeaves(op, SeparateDatabaseAndState.stateMembers, DirectionForward, func(member Operation) bool {
				state.Operations = append(state.Operations, member)
				owners = append(owners, i)
				return true
			})
		}
		projected[key], indices[key] = state, owners
	}
	return projected, indices
}

func separatedSourceError(err error, indices map[MigrationKey][]int) error {
	var failure *Error
	if errors.As(err, &failure) {
		owners := indices[MigrationKey{App: failure.App, Name: failure.Migration}]
		if i := failure.OperationIndex; i >= 0 && i < len(owners) {
			copy := *failure
			copy.OperationIndex = owners[i]
			return &copy
		}
	}
	return err
}

func separatedOperationError(step PlanStep, migration Migration, index int, group SeparateDatabaseAndState, err error) error {
	var failure *Error
	if errors.As(err, &failure) {
		return migrationError(failure.Category, failure.Code, step.Direction, migration, index, group.Kind(), err)
	}
	return migrationError(CategoryState, CodeInvalidState, step.Direction, migration, index, group.Kind(), err)
}

// Validate checks both operation trees before copying any caller-owned data.
func (op SeparateDatabaseAndState) Validate() error {
	if !identifiers.SQL(op.AppLabel) {
		return errors.New("separated migration operations require an application")
	}
	remaining := maxLoadedOperations - 1
	return op.checkChildren(0, &remaining)
}

func (op SeparateDatabaseAndState) checkChildren(depth int, remaining *int) error {
	// Each nested group contributes an object and a list to the definition.
	if depth >= 32 {
		return errors.New("separated migration operations exceed the definition depth limit")
	}
	for _, members := range [][]Operation{op.DatabaseOperations, op.StateOperations} {
		if len(members) > *remaining {
			return errors.New("separated migration operations exceed the operation limit")
		}
		*remaining -= len(members)
		for _, member := range members {
			member = operationValue(member)
			if loadedOperationWireKind(member) == "" || isNilOperation(member) || member.App() != op.AppLabel {
				return fmt.Errorf("invalid operation %T in separated migration for %s", member, op.AppLabel)
			}
			if nested, ok := member.(SeparateDatabaseAndState); ok {
				if err := nested.checkChildren(depth+1, remaining); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func cloneOperationList(list []Operation) []Operation {
	owned := slices.Clone(list)
	for i, operation := range list {
		owned[i] = cloneMigrationOperation(operation)
	}
	return owned
}

func (op SeparateDatabaseAndState) stateForward(state ProjectState) (ProjectState, error) {
	return op.stateChange(state, DirectionForward)
}

func (op SeparateDatabaseAndState) stateBackward(state ProjectState) (ProjectState, error) {
	return op.stateChange(state, DirectionBackward)
}

func (op SeparateDatabaseAndState) stateChange(state ProjectState, direction Direction) (ProjectState, error) {
	working := state
	for _, index := range operationIndices(len(op.StateOperations), direction) {
		operation := op.StateOperations[index]
		var err error
		if direction == DirectionForward {
			working, err = operation.stateForward(working)
		} else {
			working, err = operation.stateBackward(working)
		}
		if err != nil {
			return state, err
		}
	}
	return working, nil
}

func (SeparateDatabaseAndState) databaseForward(context.Context, backend.SchemaEditor, ProjectState, ProjectState) error {
	return backend.NewCapabilityError("separate_database_and_state", "separated operations require a loaded migration transaction", nil)
}
func (op SeparateDatabaseAndState) databaseBackward(ctx context.Context, editor backend.SchemaEditor, from, to ProjectState) error {
	return op.databaseForward(ctx, editor, from, to)
}

func directSeparateError(definitions []Migration, direction Direction) error {
	for _, migration := range definitions {
		for i, op := range migration.Operations {
			switch op.(type) {
			case SeparateDatabaseAndState, *SeparateDatabaseAndState:
				return migrationError(CategoryCapability, CodeUnsupported, direction, migration, i, "SeparateDatabaseAndState",
					backend.NewCapabilityError("separate_database_and_state", "separated operations require a loaded migration transaction", nil))
			}
		}
	}
	return nil
}

// Database operations see their own temporary history. On reverse, rebuild
// that history from the logical state before the group, as on forward.
func (r loadedStateReconstructor) separatedViews(
	ctx context.Context,
	builder, historical *loadedStateBuilder,
	step PlanStep,
	migration Migration,
	op SeparateDatabaseAndState,
	budget *loadedDerivedIntentBudget,
	catalog *loadedCatalogTracker,
	start int,
) ([]loadedOperationView, loadedRelationRequirements, error) {
	state, database := migration, migration
	state.Operations, database.Operations = op.StateOperations, op.DatabaseOperations
	apply := func(primary, closure *loadedStateBuilder, target Migration, direction Direction) error {
		if len(target.Operations) == 0 {
			return nil
		}
		if closure != nil {
			if err := r.applyLoadedMigrationContext(ctx, closure, target, direction); err != nil {
				return err
			}
		}
		return r.applyLoadedMigrationContext(ctx, primary, target, direction)
	}
	if step.Direction == DirectionBackward {
		if err := apply(builder, historical, state, DirectionBackward); err != nil {
			return nil, 0, err
		}
	}
	physical, physicalClosure := builder, historical
	// SQL and callbacks have no historical state transition. They can borrow
	// the current state, including the dependency closure, without copying it.
	if slices.ContainsFunc(database.Operations, func(member Operation) bool {
		switch member.(type) {
		case RunSQL, RunData:
			return false
		default:
			return true
		}
	}) {
		if historical == nil {
			return nil, 0, errors.New("separated database operations require their dependency state")
		}
		references, err := database.ReferencedModels()
		if err != nil {
			return nil, 0, err
		}
		for _, reference := range references {
			id := loadedModelIdentity{app: reference.AppLabel, model: reference.ModelName}
			declared, declaredExists := historical.storageModel(id)
			actual, actualExists := builder.storageModel(id)
			if declaredExists != actualExists || declaredExists && !declared.Equal(actual) {
				return nil, 0, fmt.Errorf("separated database model %s.%s differs from its dependency state", id.app, id.model)
			}
		}
		physical = builder.clone()
		physicalClosure = historical.clone()
		if step.Direction == DirectionBackward {
			if err := apply(physical, physicalClosure, database, DirectionForward); err != nil {
				return nil, 0, err
			}
		}
	}
	if err := budget.ConsumeNodes("database_operations", len(database.Operations)); err != nil {
		return nil, 0, err
	}
	views, needed, err := r.materializeOperationViews(ctx, physical, physicalClosure, database, step, budget, catalog, start)
	if err != nil {
		return nil, 0, err
	}
	for i := range views {
		if sql, ok := views[i].operation.(RunSQL); ok && len(sql.statements(step.Direction)) > 0 {
			views[i].separatedSQL = true
		}
	}
	if step.Direction == DirectionForward {
		if err := apply(builder, historical, state, DirectionForward); err != nil {
			return nil, 0, err
		}
	}
	return views, needed, nil
}
