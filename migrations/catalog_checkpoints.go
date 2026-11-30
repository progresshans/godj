package migrations

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/progresshans/godj/internal/migrationgraph"
	"github.com/progresshans/godj/schema/ir"
)

// Track the physical changes a separated SQL group declares for a model
// already used in this migration. A state-only rename on a fixed table also
// transfers the observed identity when a later operation uses the new name.
type loadedCatalogTracker struct {
	app      string
	observed map[string]ir.Model
	pending  map[string]migrationgraph.CatalogChange
	renames  []migrationgraph.CatalogChange
}

func (t *loadedCatalogTracker) observe(view loadedOperationView) {
	if t == nil {
		return
	}
	remember := func(app string, model ir.Model) {
		if app == t.app && model.Name != "" {
			t.observed[model.Name] = model
			if change, ok := t.pending[model.Name]; ok {
				if change.Before.Name != model.Name {
					t.renames = append(t.renames, change)
				}
				delete(t.pending, model.Name)
			}
		}
	}
	for _, item := range view.relatedModels {
		remember(item.AppLabel, item.Model)
	}
	for i, target := range view.targets {
		remember(view.sourceFields[i].Relation.Target.AppLabel, target.targetModel)
	}
	if view.beforeExists {
		remember(view.appLabel, view.before)
	}
	if view.beforeExists && (!view.afterExists || view.before.Name != view.after.Name) {
		delete(t.observed, view.before.Name)
		delete(t.pending, view.before.Name)
	}
	if view.afterExists {
		remember(view.appLabel, view.after)
	}
}

func (t *loadedCatalogTracker) finishGroup(
	group SeparateDatabaseAndState,
	direction Direction,
	start int,
	views []loadedOperationView,
	state *loadedStateBuilder,
	budget *loadedDerivedIntentBudget,
) error {
	if t == nil {
		return nil
	}
	position, onlySQL := -1, true
	for i, view := range views {
		if view.separatedSQL {
			position = start + i
		} else if _, sql := view.operation.(RunSQL); !sql {
			onlySQL = false
		}
	}
	if !onlySQL || len(t.observed) == 0 {
		return nil
	}
	stateOnly := position < 0
	if stateOnly {
		if start == 0 || !visitSeparatedLeaves(group, SeparateDatabaseAndState.stateMembers, direction, func(op Operation) bool {
			rename, ok := op.(RenameModel)
			return ok && rename.Before.DBTable == rename.After.DBTable
		}) {
			return nil
		}
		// No physical operation is added by a pure state change. The next
		// consumer can start a fresh view on the same table after this cursor.
		position = start + len(views) - 1
	}
	affected := make(map[string]bool)
	visitSeparatedLeaves(group, SeparateDatabaseAndState.stateMembers, direction, func(op Operation) bool {
		_, source := operationSourceModel(op)
		target := source
		if rename, ok := op.(RenameModel); ok {
			before, after := rename.models(direction == DirectionBackward)
			source, target = before.Name, after.Name
		}
		change, tracked := t.pending[source]
		if !tracked {
			model, ok := t.observed[source]
			if !ok {
				return true
			}
			change.Before = model
		}
		if !tracked || !stateOnly || change.StateOnly {
			change.AfterOperation, change.StateOnly = position, stateOnly
		}
		delete(t.pending, source)
		delete(affected, source)
		t.pending[target] = change
		affected[target] = true
		return true
	})
	for _, name := range slices.Sorted(maps.Keys(affected)) {
		change := t.pending[name]
		change.After = ir.Model{}
		if model, exists := state.model(loadedModelIdentity{app: t.app, model: name}); exists {
			change.After = model.value
		}
		entry := migrationgraph.MigrationIntent{FinalCatalog: []migrationgraph.CatalogChange{change}}
		if err := entry.ChargeFinalCatalog(&budget.Budget); err != nil {
			return err
		}
		change.Before, change.After = change.Before.Clone(), change.After.Clone()
		t.pending[name] = change
	}
	return nil
}

func (t *loadedCatalogTracker) finalCatalog() []migrationgraph.CatalogChange {
	changes := slices.Clone(t.renames)
	for _, change := range t.pending {
		if !change.StateOnly && !change.Before.Equal(change.After) {
			changes = append(changes, change)
		}
	}
	slices.SortFunc(changes, func(a, b migrationgraph.CatalogChange) int {
		if order := cmp.Compare(a.AfterOperation, b.AfterOperation); order != 0 {
			return order
		}
		return strings.Compare(a.Before.Name, b.Before.Name)
	})
	return changes
}
