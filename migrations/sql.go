package migrations

import (
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/progresshans/godj/migrations/backend"
	"github.com/progresshans/godj/schema/ir"
)

const (
	// CategorySQLRender classifies renderer availability, execution, and
	// canonical-shape failures without retaining an arbitrary renderer cause.
	CategorySQLRender ErrorCategory = "migration_sql_render_error"
	// CategorySQLResource classifies bounded rendered-SQL resource failures.
	CategorySQLResource ErrorCategory = "migration_sql_resource_error"
)

const (
	CodeRendererUnavailable           ErrorCode = "renderer_unavailable"
	CodeRenderFailed                  ErrorCode = "render_failed"
	CodeInvalidRenderedSQL            ErrorCode = "invalid_rendered_sql"
	CodeRenderedSQLResourceLimit      ErrorCode = "rendered_sql_resource_limit"
	migrationSQLMaxOperationGroups              = 2_048
	migrationSQLMaxStatements                   = 2_048
	migrationSQLMaxAggregateBodyBytes           = 16 << 20
)

// MigrationSQLError is the stable, secret-free failure returned by migration
// SQL projection. It deliberately has no Cause field and no Unwrap method:
// arbitrary renderer errors and partial SQL are never retained by the public
// migration core.
type MigrationSQLError struct {
	Category ErrorCategory
	Code     ErrorCode
}

func (e *MigrationSQLError) Error() string {
	if e == nil {
		return "migration SQL error"
	}
	return fmt.Sprintf("%s/%s", e.Category, e.Code)
}

// RenderMigrationSQL reconstructs the exact target's historical state from
// one loader publication, materializes its operations in execution order
// for the requested direction, and invokes renderer exactly once. It performs
// no database, history, recorder, transaction, or schema-editor I/O.
func RenderMigrationSQL(
	ctx context.Context,
	loaded LoadedDefinitionSet,
	target MigrationKey,
	direction Direction,
	renderer backend.MigrationSQLRenderer,
) ([]string, error) {
	step := PlanStep{Key: target, Direction: direction}
	if ctx == nil {
		return nil, executionContextError(step, fmt.Errorf("context is nil"))
	}
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}
	if direction != DirectionForward && direction != DirectionBackward {
		return nil, executionPlanError(CodeInvalidExecutionPlan, step, fmt.Errorf("invalid migration SQL direction"))
	}

	view, ok := loaded.view()
	if !ok {
		return nil, invalidLoadedState(Migration{}, NoOperation, "", fmt.Errorf("loaded definition set is not initialized"))
	}
	definitions := view.Values
	if err := validateLoadedDefinitionResources(definitions); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}

	// The loader owns the immutable graph. Invocation preparation checks the
	// complete chronology/readiness before exact target lookup and clones
	// operation data once so renderer callbacks cannot mutate the publication.
	reconstructor, err := buildLoadedStateReconstructor(ctx, definitions, view.Prepared)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}

	projection, err := reconstructor.targetProjection([]MigrationKey{target})
	if err != nil {
		return nil, err
	}
	if len(projection) == 0 || projection[len(projection)-1].Key != target ||
		projection[len(projection)-1].Direction != DirectionForward {
		return nil, invalidLoadedState(
			Migration{App: target.App, Name: target.Name},
			NoOperation,
			"",
			fmt.Errorf("target projection does not end with exactly one forward target"),
		)
	}
	for index := 0; index < len(projection)-1; index++ {
		if projection[index].Key == target {
			return nil, invalidLoadedState(
				Migration{App: target.App, Name: target.Name},
				NoOperation,
				"",
				fmt.Errorf("target projection repeats the exact target"),
			)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}

	// Only the target and its dependencies contribute to its historical state.
	builder := newLoadedStateBuilder()
	for _, dependency := range withoutExplicitTargets(projection, []MigrationKey{target}) {
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(dependency, err)
		}
		migration, exists := reconstructor.definitions[dependency.Key]
		if !exists {
			return nil, invalidLoadedState(
				Migration{App: dependency.Key.App, Name: dependency.Key.Name},
				NoOperation,
				"",
				fmt.Errorf("target-before projection has no migration definition"),
			)
		}
		if err := reconstructor.applyLoadedMigrationContext(ctx, builder, migration, DirectionForward); err != nil {
			return nil, err
		}
	}
	if direction == DirectionBackward {
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		migration := reconstructor.definitions[target]
		if index := irreversibleOperation(migration); index != NoOperation {
			return nil, irreversibleOperationError(migration, index)
		}
		if err := reconstructor.applyLoadedMigrationContext(ctx, builder, migration, DirectionForward); err != nil {
			return nil, err
		}
	}
	materialized, err := reconstructor.materializeLoadedStep(ctx, builder, step, false)
	if err != nil {
		return nil, err
	}
	intent := loadedBackendRelationIntent(materialized.intent)
	rules := make([]migrationSQLGroupRule, len(intent.Operations))
	for index, operation := range intent.Operations {
		if operation.Kind == backend.MigrationRenameModel && operation.Before.DBTable == operation.After.DBTable {
			rules[index].kind = migrationSQLMetadataOnly
			continue
		}
		if operation.Kind == backend.MigrationRenameField {
			before, after, err := operation.RenamedField(target.App)
			if err != nil {
				return nil, invalidLoadedState(Migration{App: target.App, Name: target.Name}, operation.OperationIndex, "RenameField", err)
			}
			if before.Column == after.Column {
				rules[index].kind = migrationSQLMetadataOnly
			}
			continue
		}
		if operation.Kind == backend.MigrationRunSQL {
			rules[index] = migrationSQLGroupRule{kind: migrationSQLAuthored, count: len(operation.Statements)}
			continue
		}
		if operation.Kind == backend.MigrationRunData {
			rules[index].kind = migrationSQLData
			continue
		}
		if operation.Kind == backend.MigrationAlterManyToMany {
			rules[index].kind = migrationSQLMetadataOnly
			changes, err := operation.AutomaticStorageChanges(target.App)
			if err != nil {
				return nil, invalidLoadedState(Migration{App: target.App, Name: target.Name}, operation.OperationIndex, "ManyToMany", err)
			}
			for _, change := range changes {
				if change.Before.DBTable != change.After.DBTable {
					rules[index].kind = migrationSQLStatementRequired
				}
			}
		}
		if operation.Kind == backend.MigrationAlterField {
			before, after, kind, err := backend.ChangedField(operation.Before, operation.After)
			if err != nil {
				return nil, invalidLoadedState(Migration{App: target.App, Name: target.Name}, operation.OperationIndex, "AlterField", err)
			}
			if kind == ir.ChangeChoices || kind == ir.ChangeStringSemantics || kind == ir.ChangeBlank || kind == ir.ChangeEditable || kind == ir.ChangeBinaryLength || kind == ir.ChangeRelation && before.Unique == after.Unique || kind == ir.ChangeIndex && before.HasColumnIndex() == after.HasColumnIndex() {
				rules[index].kind = migrationSQLMetadataOnly
				if kind == ir.ChangeRelation && before.Relation.OnDelete != after.Relation.OnDelete {
					rules[index].kind = migrationSQLBackendSpecific
				}
			} else if kind == ir.ChangeDecimalPrecision {
				rules[index].kind = migrationSQLBackendSpecific
			}
		}
	}
	request := backend.MigrationSQLRequest{
		App:       strings.Clone(target.App),
		Name:      strings.Clone(target.Name),
		Backwards: direction == DirectionBackward,
		Intent:    intent,
	}
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}

	// Renderer availability intentionally follows complete catalog validation,
	// exact lookup, target-before reconstruction, and request materialization.
	if isNilInterface(renderer) {
		return nil, newMigrationSQLError(CategorySQLRender, CodeRendererUnavailable)
	}
	groups, renderErr := renderer.RenderMigrationSQL(ctx, request)
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}
	if renderErr != nil {
		if backend.IsCapabilityError(renderErr) {
			return nil, newMigrationSQLError(CategoryCapability, CodeUnsupported)
		}
		return nil, newMigrationSQLError(CategorySQLRender, CodeRenderFailed)
	}

	return validateRenderedMigrationSQL(ctx, step, groups, rules)
}

type migrationSQLGroupRule struct {
	kind  migrationSQLGroupKind
	count int // Exact group size for an authored SQL action.
}
type migrationSQLGroupKind uint8

const (
	migrationSQLStatementRequired migrationSQLGroupKind = iota
	migrationSQLMetadataOnly
	migrationSQLBackendSpecific
	migrationSQLData
	migrationSQLAuthored
)

func validateRenderedMigrationSQL(
	ctx context.Context,
	step PlanStep,
	groups [][]string,
	rules []migrationSQLGroupRule,
) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, executionContextError(step, err)
	}
	// Resource bounds always precede semantic inspection. Keep the arithmetic
	// subtraction-based so it remains safe on every supported integer width.
	if len(groups) > migrationSQLMaxOperationGroups {
		return nil, newMigrationSQLError(CategorySQLResource, CodeRenderedSQLResourceLimit)
	}
	statementCount, total := 0, 0
	for _, group := range groups {
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		if len(group) > migrationSQLMaxStatements-statementCount {
			return nil, newMigrationSQLError(CategorySQLResource, CodeRenderedSQLResourceLimit)
		}
		statementCount += len(group)
		for _, body := range group {
			if err := ctx.Err(); err != nil {
				return nil, executionContextError(step, err)
			}
			if len(body) > migrationSQLMaxAggregateBodyBytes-total {
				return nil, newMigrationSQLError(CategorySQLResource, CodeRenderedSQLResourceLimit)
			}
			total += len(body)
		}
	}

	if len(groups) != len(rules) {
		return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
	}
	result := make([]string, 0, statementCount)
	for index, group := range groups {
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		switch rules[index].kind {
		case migrationSQLAuthored:
			if len(group) != rules[index].count {
				return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
			}
		case migrationSQLData:
			if len(group) != 1 || group[0] != backend.RunDataSQLComment {
				return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
			}
		case migrationSQLStatementRequired:
			if len(group) == 0 {
				return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
			}
		case migrationSQLMetadataOnly:
			if len(group) != 0 {
				return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
			}
			continue
		case migrationSQLBackendSpecific:
		default:
			return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
		}
		for _, body := range group {
			if err := ctx.Err(); err != nil {
				return nil, executionContextError(step, err)
			}
			if !validMigrationSQLBody(body) {
				return nil, newMigrationSQLError(CategorySQLRender, CodeInvalidRenderedSQL)
			}
			result = append(result, strings.Clone(body))
		}
	}
	return result, nil
}

func validMigrationSQLBody(body string) bool {
	if body == "" || !utf8.ValidString(body) || strings.ContainsRune(body, ';') {
		return false
	}
	if migrationSQLASCIIWhitespace(body[0]) || migrationSQLASCIIWhitespace(body[len(body)-1]) {
		return false
	}
	for _, character := range body {
		if character != '\n' && unicode.IsControl(character) {
			return false
		}
	}
	return true
}

func migrationSQLASCIIWhitespace(value byte) bool {
	switch value {
	case ' ', '\t', '\n', '\v', '\f', '\r':
		return true
	default:
		return false
	}
}

func newMigrationSQLError(category ErrorCategory, code ErrorCode) *MigrationSQLError {
	return &MigrationSQLError{
		Category: category,
		Code:     code,
	}
}
