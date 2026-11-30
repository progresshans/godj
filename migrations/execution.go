package migrations

import (
	"context"
	"errors"
	"fmt"

	"github.com/progresshans/godj/schema/ir"
)

type preparedPlanStep struct {
	step      PlanStep
	migration Migration
	after     ProjectState
}

// ExecutePlan runs an already-planned, single-direction sequence one
// migration transaction at a time. It validates the complete definition,
// plan, and historical state transition sequence before the first backend
// transaction starts.
func (e DirectExecutor) ExecutePlan(
	ctx context.Context,
	before ProjectState,
	definitions []Migration,
	plan []PlanStep,
) (ProjectState, error) {
	if ctx == nil {
		return before.Clone(), executionContextError(PlanStep{}, errors.New("context is nil"))
	}
	if err := ctx.Err(); err != nil {
		return before.Clone(), executionContextError(PlanStep{}, err)
	}
	var direction Direction
	if len(plan) != 0 {
		direction = plan[0].Direction
	}
	if projectStateRequiresRelationLifecycle(before) || definitionsContainRelation(definitions) {
		unsupported := relationMigrationUnsupported(definitions, direction, errors.New("direct ExecutePlan relation execution is not loader-authorized"))
		if err := ctx.Err(); err != nil {
			return before.Clone(), executionContextError(PlanStep{}, err)
		}
		return before.Clone(), unsupported
	}

	// Snapshot caller-owned slices and the built-in operation values before
	// preflight. Operations are sealed by their package-private marker method;
	// the known built-ins are deep-copied below.
	if err := directSeparateError(definitions, direction); err != nil {
		return before.Clone(), err
	}
	definitionSnapshot := cloneMigrationDefinitions(definitions)
	planSnapshot := append([]PlanStep(nil), plan...)
	if err := ctx.Err(); err != nil {
		return before.Clone(), executionContextError(PlanStep{}, err)
	}
	if len(planSnapshot) == 0 {
		return before.Clone(), nil
	}
	prepared, err := preflightPlan(ctx, before, definitionSnapshot, planSnapshot)
	if err != nil {
		return before.Clone(), err
	}

	working := before.Clone()
	for _, preparedStep := range prepared {
		// This is both the pre-step gate and the between-step gate. Apply and
		// Unapply repeat the check immediately before backend access.
		if err := ctx.Err(); err != nil {
			return working.Clone(), executionContextError(preparedStep.step, err)
		}

		if preparedStep.step.Direction == DirectionForward {
			_, err = e.Apply(ctx, working, preparedStep.migration)
		} else {
			_, err = e.Unapply(ctx, working, preparedStep.migration)
		}
		if err != nil {
			// Apply/Unapply return the input state on failure. ExecutePlan owns
			// the plan-level durable state and deliberately preserves the
			// original structured error and all of its causes.
			return working.Clone(), err
		}
		working = preparedStep.after.Clone()
	}

	// Do not re-check context here. A cancellation observed only after the
	// final migration commit cannot undo that durable success.
	return working.Clone(), nil
}

func preflightPlan(
	ctx context.Context,
	before ProjectState,
	definitions []Migration,
	plan []PlanStep,
) ([]preparedPlanStep, error) {
	byKey := make(map[MigrationKey]Migration, len(definitions))
	for index, migration := range definitions {
		key := migration.Key()
		if !validMigrationKey(key) {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				PlanStep{Key: key},
				fmt.Errorf("definition[%d] has an invalid migration key", index),
			)
		}
		if _, exists := byKey[key]; exists {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				PlanStep{Key: key},
				fmt.Errorf("definition[%d] duplicates migration %s.%s", index, key.App, key.Name),
			)
		}
		byKey[key] = migration
	}

	seen := make(map[MigrationKey]struct{}, len(plan))
	var direction Direction
	for index, step := range plan {
		if !validMigrationKey(step.Key) {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("plan[%d] has an invalid migration key", index),
			)
		}
		if step.Direction != DirectionForward && step.Direction != DirectionBackward {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("plan[%d] has invalid direction %q", index, step.Direction),
			)
		}
		if _, exists := seen[step.Key]; exists {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("plan[%d] duplicates migration %s.%s", index, step.Key.App, step.Key.Name),
			)
		}
		seen[step.Key] = struct{}{}
		if _, exists := byKey[step.Key]; !exists {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("plan[%d] has no definition for migration %s.%s", index, step.Key.App, step.Key.Name),
			)
		}
		if direction == "" {
			direction = step.Direction
			continue
		}
		if step.Direction != direction {
			return nil, executionPlanError(
				CodeMixedDirections,
				step,
				fmt.Errorf("plan[%d] direction %q differs from plan direction %q", index, step.Direction, direction),
			)
		}
	}

	working := before.Clone()
	prepared := make([]preparedPlanStep, 0, len(plan))
	for _, step := range plan {
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		migration := byKey[step.Key]
		_, after, err := preflight(working, migration, step.Direction)
		if err != nil {
			return nil, err
		}
		prepared = append(prepared, preparedPlanStep{
			step:      step,
			migration: migration,
			after:     after.Clone(),
		})
		working = after
	}
	return prepared, nil
}

func executionPlanError(code ErrorCode, step PlanStep, cause error) *Error {
	return migrationError(
		CategoryExecution,
		code,
		step.Direction,
		Migration{App: step.Key.App, Name: step.Key.Name},
		NoOperation,
		"",
		cause,
	)
}

func executionContextError(step PlanStep, cause error) *Error {
	return executionPlanError(CodeOperationFailed, step, cause)
}

func cloneMigrationDefinitions(definitions []Migration) []Migration {
	cloned := make([]Migration, len(definitions))
	for index, definition := range definitions {
		cloned[index] = definition
		cloned[index].Dependencies = append([]MigrationKey(nil), definition.Dependencies...)
		cloned[index].Operations = make([]Operation, len(definition.Operations))
		for operationIndex, operation := range definition.Operations {
			cloned[index].Operations[operationIndex] = cloneMigrationOperation(operation)
		}
	}
	return cloned
}

func cloneMigrationOperation(operation Operation) Operation {
	switch operation := operationValue(operation).(type) {
	case SeparateDatabaseAndState:
		if err := operation.Validate(); err != nil {
			return nil
		}
		operation.DatabaseOperations = cloneOperationList(operation.DatabaseOperations)
		operation.StateOperations = cloneOperationList(operation.StateOperations)
		return operation
	case RunSQL:
		return operation.Clone()
	case RunData:
		operation.Models = append([]ir.ModelIdentity(nil), operation.Models...)
		return operation
	case AddManyToMany:
		operation.Field = operation.Field.Clone()
		return operation
	case RemoveManyToMany:
		operation.Field = operation.Field.Clone()
		return operation
	case RenameManyToMany:
		operation.Before, operation.After = operation.Before.Clone(), operation.After.Clone()
		return operation
	case AlterManyToMany:
		operation.Before, operation.After = operation.Before.Clone(), operation.After.Clone()
		return operation
	case RenameModel:
		operation.Before, operation.After = operation.Before.Clone(), operation.After.Clone()
		return operation
	case DeleteModel:
		operation.Model = operation.Model.Clone()
		return operation
	case CreateModel:
		operation.Model = operation.Model.Clone()
		return operation
	case AddField:
		operation.Field = cloneMigrationField(operation.Field)
		return operation
	case RemoveField:
		operation.Field = cloneMigrationField(operation.Field)
		return operation
	case AddConstraint:
		operation.Constraint = operation.Constraint.Clone()
		return operation
	case RemoveConstraint:
		operation.Constraint = operation.Constraint.Clone()
		return operation
	case RenameField:
		operation.Before, operation.After = operation.Before.Clone(), operation.After.Clone()
		return operation
	case AlterField:
		operation.Before, operation.After = operation.Before.Clone(), operation.After.Clone()
		return operation
	default:
		return operation
	}
}

// operationValue borrows built-in inputs without copying nested IR. Input
// resource scans use this before allocation; snapshots clone the returned
// value once. Nil pointers and unrecognized implementations remain visible to
// each caller's error policy rather than invoking methods on a nil receiver.
func operationValue(operation Operation) Operation {
	switch value := operation.(type) {
	case *SeparateDatabaseAndState:
		if value != nil {
			return *value
		}
	case *RunSQL:
		if value != nil {
			return *value
		}
	case *RunData:
		if value != nil {
			return *value
		}
	case *AddManyToMany:
		if value != nil {
			return *value
		}
	case *RemoveManyToMany:
		if value != nil {
			return *value
		}
	case *RenameManyToMany:
		if value != nil {
			return *value
		}
	case *AlterManyToMany:
		if value != nil {
			return *value
		}
	case *RenameModel:
		if value != nil {
			return *value
		}
	case *DeleteModel:
		if value != nil {
			return *value
		}
	case *CreateModel:
		if value != nil {
			return *value
		}
	case *AddField:
		if value != nil {
			return *value
		}
	case *RemoveField:
		if value != nil {
			return *value
		}
	case *AddConstraint:
		if value != nil {
			return *value
		}
	case *RemoveConstraint:
		if value != nil {
			return *value
		}
	case *RenameField:
		if value != nil {
			return *value
		}
	case *AlterField:
		if value != nil {
			return *value
		}
	}
	return operation
}

func cloneMigrationField(field ir.Field) ir.Field {
	return field.Clone()
}
