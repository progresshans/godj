package migrationgraph

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/schema/ir"
)

// CatalogPhase covers [Start, End) in execution order. Its graph describes
// the catalog immediately before and after those operations.
type CatalogPhase struct {
	Start, End int
	Graph      MigrationGraphPlan
}

type catalogPhaseChanges struct {
	steps [][]graphChange
	names catalogNames
}

// CatalogPhases returns the intermediate catalog checks. An empty result
// means the original single physical history covers the entire migration.
func (plan MigrationGraphPlan) CatalogPhases() []CatalogPhase {
	return slices.Clone(plan.phases)
}

func resolveCatalogPhases(app string, unapply bool, intent MigrationIntent, starts []int, at map[int][]CatalogChange) (MigrationGraphPlan, error) {
	var plan MigrationGraphPlan
	initial := make(map[ir.ModelIdentity]ir.Model)
	final := make(map[ir.ModelIdentity]ir.Model)
	seen := make(map[ir.ModelIdentity]bool)
	declared := make(map[ir.ModelIdentity]ir.Model)
	origins := make(catalogNames)
	budget := irresource.New(irresource.Limits{Fields: migrationGraphMaxFields, StringBytes: migrationGraphMaxStringBytes, Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes})
	var changes []catalogPhaseChanges
	start := 0
	for _, end := range append(starts, len(intent.Operations)) {
		part := MigrationIntent{Operations: intent.Operations[start:end]}
		var steps [][]graphChange
		phase, err := resolveContinuousGraph(app, unapply, part, start, len(intent.Operations), &steps)
		if err != nil {
			return MigrationGraphPlan{}, err
		}
		plan.phases = append(plan.phases, CatalogPhase{Start: start, End: end, Graph: phase})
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
			if expected, known := declared[id]; known && !expected.Equal(model) {
				return MigrationGraphPlan{}, fmt.Errorf("next observation of %s.%s differs from the declared catalog change", id.AppLabel, id.ModelName)
			}
			delete(declared, id)
			if !seen[id] {
				prior, changed := ir.RebindModelReferences(model, origins)
				if changed {
					if err := budget.ScanModel("catalog.initial_reference", prior); err != nil {
						return MigrationGraphPlan{}, err
					}
				}
				initial[id] = prior
			}
			seen[id] = true
			delete(final, id)
		}
		for _, change := range phase.storage {
			if change.Before.Name != change.After.Name {
				origins.advance([]graphChange{{app, change}})
			}
			if change.Before.Name == "" && change.After.Name != "" {
				id := ir.ModelIdentity{AppLabel: app, ModelName: change.After.Name}
				if existing, known := declared[id]; known && existing.Name != "" {
					return MigrationGraphPlan{}, fmt.Errorf("migration creates model %s.%s already declared by separated SQL", app, id.ModelName)
				}
				delete(declared, id)
			}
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
		}
		var renamed catalogNames
		if updates := at[end-1]; len(updates) != 0 {
			applied, err := catalogStorageChanges(app, updates, &budget)
			if err != nil {
				return MigrationGraphPlan{}, err
			}
			renamed = origins.advance(applied)
			if err := applyCatalogAt(applied, renamed, final, seen, declared, &budget); err != nil {
				return MigrationGraphPlan{}, err
			}
			steps = append(steps, applied)
			for _, change := range applied {
				if change.Before.Name != change.After.Name || change.Before.DBTable != change.After.DBTable {
					plan.storage = append(plan.storage, ModelChange{Before: change.Before.Clone(), After: change.After.Clone()})
				}
			}
		}
		changes = append(changes, catalogPhaseChanges{steps, renamed})
		start = end
	}
	var err error
	if plan.initial, err = migrationGraphBoundary(initial); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration catalog initial boundary: %w", err)
	}
	if plan.final, err = migrationGraphBoundary(final); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration catalog final boundary: %w", err)
	}
	if err := plan.checkCatalogFieldNames(changes, &budget); err != nil {
		return MigrationGraphPlan{}, err
	}
	return plan, nil
}

// Overlay the shapes consumed after SQL and preserve reverse names owned by
// every other model, even during a transient change in a later phase.
func (plan MigrationGraphPlan) checkCatalogFieldNames(changes []catalogPhaseChanges, budget *irresource.Budget) error {
	visible := maps.Clone(plan.initial.models)
	var chronology [][]graphChange
	for i, phase := range plan.phases {
		var refreshed []graphChange
		for _, id := range phase.Graph.initial.order {
			model := phase.Graph.initial.models[id]
			if previous, ok := visible[id]; !ok || !previous.Equal(model) {
				refreshed = append(refreshed, graphChange{id.AppLabel, ModelChange{Before: previous, After: model}})
			}
			visible[id] = model
		}
		chronology = append(chronology, refreshed)
		boundary := changes[i]
		for j, step := range boundary.steps {
			for _, change := range step {
				if change.Before.Name != "" {
					delete(visible, ir.ModelIdentity{AppLabel: change.app, ModelName: change.Before.Name})
				}
			}
			if j == len(boundary.steps)-1 && len(boundary.names) != 0 {
				peers, err := boundary.names.rebind(visible, budget)
				if err != nil {
					return err
				}
				step = append(step, peers...)
			}
			chronology = append(chronology, step)
			for _, change := range step {
				if change.After.Name != "" {
					visible[ir.ModelIdentity{AppLabel: change.app, ModelName: change.After.Name}] = change.After
				}
			}
		}
	}
	return plan.checkFieldNames(chronology)
}

// Each declaration belongs to a physical boundary in execution order.
// Validate the inventory before reconstructing either direction.
func catalogChangesByPosition(app string, intent MigrationIntent) (map[int][]CatalogChange, error) {
	if len(intent.FinalCatalog) == 0 {
		return nil, nil
	}
	at := make(map[int][]CatalogChange)
	for i, change := range intent.FinalCatalog {
		if change.Before.Name == "" {
			return nil, fmt.Errorf("catalog change requires a previously observed source")
		}
		if i > 0 {
			prior := intent.FinalCatalog[i-1]
			if prior.AfterOperation > change.AfterOperation || (prior.AfterOperation == change.AfterOperation && prior.Before.Name >= change.Before.Name) {
				return nil, fmt.Errorf("catalog changes must be ordered by physical position and unique source name")
			}
		}
		pos := change.AfterOperation
		if pos < 0 || pos >= len(intent.Operations) {
			return nil, fmt.Errorf("catalog change is outside the physical operation inventory")
		}
		if change.StateOnly {
			if pos+1 == len(intent.Operations) {
				return nil, fmt.Errorf("a state-only catalog alias requires a following consumer")
			}
			rename := MigrationOperation{Kind: MigrationRenameModel, Before: change.Before, After: change.After}
			tables, err := rename.StorageChanges(app)
			if err != nil {
				return nil, fmt.Errorf("state-only catalog alias: %w", err)
			}
			for _, table := range tables {
				if table.Before.DBTable != table.After.DBTable {
					return nil, fmt.Errorf("state-only catalog alias changes its physical table")
				}
			}
		} else if !intent.Operations[pos].SeparatedSQL {
			return nil, fmt.Errorf("catalog change requires separated SQL at its declared position")
		}
		if change.After.Name == "" && !reflect.DeepEqual(change.After, ir.Model{}) {
			return nil, fmt.Errorf("invalid catalog removal for %s", change.Before.Name)
		}
		at[pos] = append(at[pos], change)
	}
	return at, nil
}

// The prior typed scope must actually have observed the source. Retire the
// old identity here so a later read can legitimately introduce the new name.
func applyCatalogAt(changes []graphChange, moves catalogNames, visible map[ir.ModelIdentity]ir.Model, seen map[ir.ModelIdentity]bool, declared map[ir.ModelIdentity]ir.Model, budget *irresource.Budget) error {
	for _, change := range changes {
		if change.Before.Name == "" {
			continue
		}
		id := ir.ModelIdentity{AppLabel: change.app, ModelName: change.Before.Name}
		if current, ok := visible[id]; !ok || !current.Equal(change.Before) {
			return fmt.Errorf("catalog model %s.%s differs from its preceding observation", change.app, id.ModelName)
		}
		delete(visible, id)
		declared[id] = ir.Model{}
	}
	peers, err := moves.rebind(visible, budget)
	if err != nil {
		return err
	}
	for _, peer := range peers {
		id := ir.ModelIdentity{AppLabel: peer.app, ModelName: peer.After.Name}
		if _, ok := declared[id]; ok {
			declared[id] = peer.After
		}
	}
	for _, change := range changes {
		if change.After.Name == "" {
			continue
		}
		id := ir.ModelIdentity{AppLabel: change.app, ModelName: change.After.Name}
		if _, exists := visible[id]; exists {
			return fmt.Errorf("catalog change collides with existing model %s.%s", change.app, id.ModelName)
		}
		visible[id], declared[id], seen[id] = change.After, change.After, true
	}
	return nil
}
