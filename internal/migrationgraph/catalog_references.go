package migrationgraph

import (
	"cmp"
	"maps"
	"slices"

	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/schema/ir"
)

// A logical rename also moves the storage owned by its automatic many-to-many
// fields. Match the same field across the two declared states. A group may
// also add or remove a field alongside the rename.
func catalogStorageChanges(app string, updates []CatalogChange, budget *irresource.Budget) ([]graphChange, error) {
	var changes []graphChange
	for _, update := range updates {
		changes = append(changes, graphChange{app, update.ModelChange})
		if update.Before.Name == "" || update.After.Name == "" || update.Before.Name == update.After.Name ||
			len(update.Before.ManyToMany)+len(update.After.ManyToMany) == 0 {
			continue
		}
		old := make(map[string]ir.Model)
		for _, field := range update.Before.ManyToMany {
			if field.Through == nil {
				model, err := deriveAutomaticStorage(budget, app, update.Before, field)
				if err != nil {
					return nil, err
				}
				old[field.Name] = model
			}
		}
		for _, field := range update.After.ManyToMany {
			if field.Through == nil {
				model, err := deriveAutomaticStorage(budget, app, update.After, field)
				if err != nil {
					return nil, err
				}
				changes = append(changes, graphChange{app, ModelChange{old[field.Name], model}})
				delete(old, field.Name)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(old)) {
			changes = append(changes, graphChange{app, ModelChange{Before: old[name]}})
		}
	}
	return changes, nil
}

type catalogNames map[ir.ModelIdentity]ir.ModelIdentity

// advance records where a target existed on entry to the migration, so a
// peer first seen afterwards can be checked against the original catalog.
func (origins catalogNames) advance(changes []graphChange) catalogNames {
	var forward, movedOrigins catalogNames
	for _, change := range changes {
		if change.Before.Name == change.After.Name || change.Before.Name == "" || change.After.Name == "" {
			continue
		}
		from := ir.ModelIdentity{AppLabel: change.app, ModelName: change.Before.Name}
		to := ir.ModelIdentity{AppLabel: change.app, ModelName: change.After.Name}
		if forward == nil {
			forward, movedOrigins = make(catalogNames), make(catalogNames)
		}
		forward[from] = to
		origin, ok := origins[from]
		if !ok {
			origin = from
		}
		if origin != to {
			movedOrigins[to] = origin
		}
	}
	for _, change := range changes {
		if change.Before.Name != change.After.Name {
			delete(origins, ir.ModelIdentity{AppLabel: change.app, ModelName: change.Before.Name})
			delete(origins, ir.ModelIdentity{AppLabel: change.app, ModelName: change.After.Name})
		}
	}
	maps.Copy(origins, movedOrigins)
	return forward
}

// Only the reference identities move. Every other field on a previously
// observed peer remains available for independent physical verification.
func (moves catalogNames) rebind(models map[ir.ModelIdentity]ir.Model, budget *irresource.Budget) ([]graphChange, error) {
	if len(moves) == 0 {
		return nil, nil
	}
	var changed []graphChange
	for id, before := range models {
		if err := budget.ConsumeNodes("catalog.references", 1+len(before.Fields)+len(before.ManyToMany)); err != nil {
			return nil, err
		}
		if after, rebound := ir.RebindModelReferences(before, moves); rebound {
			if err := budget.ScanModel("catalog.reference", after); err != nil {
				return nil, err
			}
			changed = append(changed, graphChange{id.AppLabel, ModelChange{before, after}})
			models[id] = after
		}
	}
	slices.SortFunc(changed, func(a, b graphChange) int {
		return cmp.Or(cmp.Compare(a.app, b.app), cmp.Compare(a.After.Name, b.After.Name))
	})
	return changed, nil
}
