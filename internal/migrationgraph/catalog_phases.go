package migrationgraph

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/progresshans/godj/schema/ir"
)

// CatalogPhase covers [Start, End) in execution order. Its graph describes
// the catalog immediately before and after those operations.
type CatalogPhase struct {
	Start, End int
	Graph      MigrationGraphPlan
}

// CatalogPhases returns the intermediate catalog checks. An empty result
// means the original single physical history covers the entire migration.
func (plan MigrationGraphPlan) CatalogPhases() []CatalogPhase {
	return slices.Clone(plan.phases)
}

func resolveCatalogPhases(app string, unapply bool, intent MigrationIntent, starts []int) (MigrationGraphPlan, error) {
	var plan MigrationGraphPlan
	initial := make(map[ir.ModelIdentity]ir.Model)
	final := make(map[ir.ModelIdentity]ir.Model)
	seen := make(map[ir.ModelIdentity]bool)
	lastObserved := make(map[ir.ModelIdentity]int)
	var changes [][][]graphChange
	start := 0
	for _, end := range append(starts, len(intent.Operations)) {
		part := MigrationIntent{Operations: intent.Operations[start:end]}
		var steps [][]graphChange
		phase, err := resolveContinuousGraph(app, unapply, part, start, len(intent.Operations), &steps)
		if err != nil {
			return MigrationGraphPlan{}, err
		}
		plan.phases = append(plan.phases, CatalogPhase{Start: start, End: end, Graph: phase})
		changes = append(changes, steps)
		plan.operations = append(plan.operations, phase.operations...)
		plan.storage = append(plan.storage, phase.storage...)
		for _, origin := range phase.inputs {
			if origin.CreatedAt >= 0 {
				origin.CreatedAt += start
			}
			plan.inputs = append(plan.inputs, origin)
		}
		// A later scope supersedes only the models it observes. The final
		// verification must still detect changes to unrelated tables made by
		// opaque SQL, including re-created tables from an earlier deletion.
		for id, model := range phase.initial.models {
			if !seen[id] {
				initial[id] = model
			}
			seen[id] = true
			delete(final, id)
		}
		for _, change := range phase.storage {
			for _, model := range []ir.Model{change.Before, change.After} {
				if model.Name != "" {
					id := ir.ModelIdentity{AppLabel: app, ModelName: model.Name}
					seen[id] = true
					delete(final, id)
				}
			}
		}
		for id, model := range phase.final.models {
			seen[id] = true
			final[id] = model
			lastObserved[id] = end - 1
		}
		start = end
	}
	var err error
	if plan.initial, err = migrationGraphBoundary(initial); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration catalog initial boundary: %w", err)
	}
	finalChanges, err := applyFinalCatalog(app, intent, final, lastObserved)
	if err != nil {
		return MigrationGraphPlan{}, err
	}
	for _, change := range finalChanges {
		if change.Before.DBTable != change.After.DBTable {
			plan.storage = append(plan.storage, ModelChange{Before: change.Before.Clone(), After: change.After.Clone()})
		}
	}
	if plan.final, err = migrationGraphBoundary(final); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration catalog final boundary: %w", err)
	}
	// Overlay the shapes consumed after SQL and preserve reverse names owned by
	// every other model, even during a transient change in a later phase.
	visible := maps.Clone(initial)
	var chronology [][]graphChange
	for i, phase := range plan.phases {
		var refreshed []graphChange
		for _, id := range phase.Graph.initial.order {
			model := phase.Graph.initial.models[id]
			if previous, ok := visible[id]; !ok || !previous.Equal(model) {
				refreshed = append(refreshed, graphChange{id.AppLabel, ModelChange{Before: previous, After: model}})
			}
			delete(visible, id)
		}
		chronology = append(chronology, refreshed)
		chronology = append(chronology, changes[i]...)
		maps.Copy(visible, phase.Graph.final.models)
	}
	chronology = append(chronology, finalChanges)
	if err := plan.checkFieldNames(chronology); err != nil {
		return MigrationGraphPlan{}, err
	}
	return plan, nil
}

// Apply only declarations attached to SQL after the last typed observation.
// Removing all old identities first permits an explicitly declared rename.
func applyFinalCatalog(app string, intent MigrationIntent, final map[ir.ModelIdentity]ir.Model, lastObserved map[ir.ModelIdentity]int) ([]graphChange, error) {
	var changes []graphChange
	for i, change := range intent.FinalCatalog {
		id := ir.ModelIdentity{AppLabel: app, ModelName: change.Before.Name}
		if current, ok := final[id]; !ok || !current.Equal(change.Before) {
			return nil, fmt.Errorf("final catalog model %s.%s differs from its last observation", app, id.ModelName)
		}
		if i > 0 && intent.FinalCatalog[i-1].Before.Name >= id.ModelName {
			return nil, fmt.Errorf("final catalog model names must be unique and sorted")
		}
		pos := change.SQLPosition
		if pos <= lastObserved[id] || pos >= len(intent.Operations) || !intent.Operations[pos].SeparatedSQL {
			return nil, fmt.Errorf("final catalog model %s.%s requires subsequent separated SQL", app, id.ModelName)
		}
		if change.After.Name == "" && !reflect.DeepEqual(change.After, ir.Model{}) {
			return nil, fmt.Errorf("invalid final catalog removal for %s.%s", app, id.ModelName)
		}
		delete(final, id)
		changes = append(changes, graphChange{app, change.ModelChange})
	}
	for _, change := range changes {
		if change.After.Name == "" {
			continue
		}
		id := ir.ModelIdentity{AppLabel: app, ModelName: change.After.Name}
		if _, exists := final[id]; exists {
			return nil, fmt.Errorf("final catalog change collides with %s.%s", app, id.ModelName)
		}
		final[id] = change.After
	}
	return changes, nil
}
