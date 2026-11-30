package migrations

import (
	"context"
	"errors"

	"github.com/progresshans/godj/internal/identifiers"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/migrations/backend"
)

// SQLStatement is one project-authored migration statement with typed parameters.
type SQLStatement = migrationsql.Statement

// RunSQL executes its statements in declaration order on the migration
// transaction. A non-nil empty list is a no-op. A nil Reverse is irreversible.
// The operation has no effect on the historical model state.
type RunSQL struct {
	AppLabel string
	Forward  []SQLStatement
	Reverse  []SQLStatement
}

func (RunSQL) operation()     {}
func (RunSQL) Kind() string   { return "RunSQL" }
func (op RunSQL) App() string { return op.AppLabel }

func (op RunSQL) Validate() error {
	if !identifiers.SQL(op.AppLabel) || op.Forward == nil {
		return errors.New("RunSQL requires an application and an explicit forward action")
	}
	if err := migrationsql.Validate(op.Forward); err != nil {
		return err
	}
	return migrationsql.Validate(op.Reverse)
}

func (op RunSQL) Clone() RunSQL {
	op.Forward = migrationsql.Clone(op.Forward)
	op.Reverse = migrationsql.Clone(op.Reverse)
	return op
}

func (op RunSQL) statements(direction Direction) []SQLStatement {
	if direction == DirectionBackward {
		// Planning an irreversible reverse still exposes the operation index.
		// The lifecycle rejects that step before opening its transaction.
		if op.Reverse == nil {
			return []SQLStatement{}
		}
		return op.Reverse
	}
	return op.Forward
}

func (RunSQL) stateForward(s ProjectState) (ProjectState, error)  { return s, nil }
func (RunSQL) stateBackward(s ProjectState) (ProjectState, error) { return s, nil }
func (RunSQL) databaseForward(context.Context, backend.SchemaEditor, ProjectState, ProjectState) error {
	return backend.NewCapabilityError("run_sql", "RunSQL requires a loaded, revision-fenced transaction", nil)
}
func (op RunSQL) databaseBackward(ctx context.Context, ed backend.SchemaEditor, from, to ProjectState) error {
	return op.databaseForward(ctx, ed, from, to)
}
