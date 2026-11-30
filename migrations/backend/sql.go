package backend

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/query"
	"github.com/progresshans/godj/schema/ir"
)

// RunDataSQLComment occupies its original position among projected DDL.
// Replaying the executable function requires the migration lifecycle.
const RunDataSQLComment = "-- RunData has no SQL statements to display"

// MigrationSQLRequest carries one complete, directionally ordered migration
// intent together with its loader-owned identity. Renderers must treat the
// request as immutable. The result has exactly one statement group per
// operation, in the same order. Each group contains zero or more ordered,
// semicolon-free, nonempty statement bodies. An operation without physical SQL
// has an empty group, preserving its identity in mixed migration plans.
// CreateModel/AddField and uniqueness changes require at least one statement;
// choices-only AlterField requires an empty group. Decimal precision changes
// use an empty SQLite group or a PostgreSQL ALTER statement. Relation delete
// policy changes may require backend-specific constraint edits or a table remake.
type MigrationSQLRequest struct {
	App       string
	Name      string
	Backwards bool
	Intent    MigrationIntent
}

// Transition identifies the state change used to validate and compile the intent.
func (request MigrationSQLRequest) Transition() HistoryTransition {
	kind := HistoryTransitionApply
	if request.Backwards {
		kind = HistoryTransitionUnapply
	}
	return HistoryTransition{Kind: kind, Migration: AppliedMigration{App: request.App, Name: request.Name}}
}

// MigrationSQLRenderer projects one migration intent to SQL without
// opening a database, reading applied history, or beginning a transaction.
// Implementations are cooperative with context cancellation.
type MigrationSQLRenderer interface {
	RenderMigrationSQL(context.Context, MigrationSQLRequest) ([][]string, error)
}

// SQLStatement is the typed statement in a sealed RunSQL operation.
type SQLStatement = migrationsql.Statement

// SQLTransaction executes the statement group already sealed at this index.
type SQLTransaction interface {
	RunSQL(context.Context, int) error
}

type migrationSQLExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// ExecuteSQL sends each command to the borrowed transaction with separate driver arguments.
func ExecuteSQL(ctx context.Context, db migrationSQLExecutor, list []SQLStatement, namespace string, placeholder func(int) string, bind func(query.Value) (any, error)) error {
	if ctx == nil || db == nil || placeholder == nil || bind == nil {
		return errors.New("migration SQL requires a context, transaction and parameter compiler")
	}
	for i, s := range list {
		if err := ctx.Err(); err != nil {
			return err
		}
		var args []any
		statement, err := expandSQLStatement(s, namespace, func(n int, v query.Value) (string, error) {
			arg, err := bind(v)
			if err != nil {
				return "", err
			}
			args = append(args, arg)
			return placeholder(n), nil
		})
		if err != nil {
			return err
		}
		if _, err = db.ExecContext(ctx, statement, args...); err != nil {
			return fmt.Errorf("execute migration SQL statement %d: %w", i, err)
		}
	}
	return ctx.Err()
}

// RenderSQL uses the same template and the backend scalar literals without acquiring a connection.
func RenderSQL(ctx context.Context, list []SQLStatement, namespace string, literal func(query.Value) (string, error)) ([]string, error) {
	if ctx == nil || literal == nil {
		return nil, errors.New("migration SQL requires a context and literal compiler")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(list))
	for _, s := range list {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		statement, err := expandSQLStatement(s, namespace, func(_ int, v query.Value) (string, error) { return literal(v) })
		if err != nil {
			return nil, err
		}
		out = append(out, statement)
	}
	return out, nil
}

func expandSQLStatement(s SQLStatement, namespace string, f func(int, query.Value) (string, error)) (string, error) {
	return migrationsql.Expand(s, namespace, func(n int, p *ir.Scalar) (string, error) {
		if p == nil {
			return f(n, query.Null())
		}
		v, err := query.ValueFromScalar(*p)
		if err != nil {
			return "", err
		}
		return f(n, v)
	})
}
