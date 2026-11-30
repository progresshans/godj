package migrationgraph

import (
	"fmt"
	"reflect"
	"slices"
	"sort"

	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/schema/ir"
)

const (
	migrationGraphMaxModels      = 2_048
	migrationGraphMaxFields      = 2_048
	migrationGraphMaxStringBytes = 1 << 20
	migrationGraphMaxBytes       = 16 << 20
	migrationGraphMaxNodes       = 262_144
)

// MigrationModel names one exact historical model independently of its table
// spelling. App identity is required because equal model names in different
// apps are distinct vertices of a relation graph.
type MigrationModel struct {
	AppLabel string
	Model    ir.Model
}

func (model MigrationModel) Identity() ir.ModelIdentity {
	return ir.ModelIdentity{AppLabel: model.AppLabel, ModelName: model.Model.Name}
}

// RelationGraph is a detached, closed historical graph rooted at one
// operation's relation-bearing model boundary. Models and edges occur once;
// a self edge or a cycle never recursively embeds another model snapshot.
// Its zero value is not a resolved graph. Accessors return detached IR.
type RelationGraph struct {
	root   ir.ModelIdentity
	models map[ir.ModelIdentity]ir.Model
	keys   map[ir.ModelIdentity]ir.Field
	order  []ir.ModelIdentity
	tables map[string]ir.ModelIdentity
}

// NewRelationGraph validates an exact, normalized source boundary and all
// transitively reachable target models. Related excludes the source, contains
// no unreachable models, and is ordered by app/model identity. This function
// performs no I/O and does not decide migration chronology or physical schema
// compatibility; those checks remain with the intent and backend owners.
func NewRelationGraph(source MigrationModel, related []MigrationModel) (RelationGraph, error) {
	return newRelationGraph(source, related, graphFromSource)
}

type graphReachability uint8

const (
	graphFromSource graphReachability = iota
	graphWithIncoming
	graphWithOwnedIncoming
	graphForest
)

func newRelationGraph(source MigrationModel, related []MigrationModel, reachability graphReachability) (RelationGraph, error) {
	modelLimit := migrationGraphMaxModels
	if reachability == graphForest {
		modelLimit = migrationGraphMaxNodes
	}
	if len(related) >= modelLimit {
		return RelationGraph{}, fmt.Errorf("relation graph has more than %d models", modelLimit)
	}
	budget := irresource.New(irresource.Limits{
		Fields: migrationGraphMaxFields, StringBytes: migrationGraphMaxStringBytes,
		Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes,
	})
	// Boundary forests derive every source app from a transition, so its
	// immutable string is shared rather than copied per model. Count each
	// distinct app once here. Raw operation/intent scans still charge every
	// caller-supplied occurrence before constructing this compact inventory.
	apps := make(map[string]struct{})
	scan := func(path string, model MigrationModel) error {
		if reachability != graphForest {
			return scanMigrationGraphModel(&budget, path, model)
		}
		if _, seen := apps[model.AppLabel]; !seen {
			if err := budget.ConsumeString(path+".app", model.AppLabel); err != nil {
				return err
			}
			apps[model.AppLabel] = struct{}{}
		}
		return budget.ScanModel(path+".model", model.Model)
	}
	if err := scan("source", source); err != nil {
		return RelationGraph{}, err
	}
	if err := budget.ConsumeNodes("related", len(related)); err != nil {
		return RelationGraph{}, err
	}
	for index, model := range related {
		if err := scan(fmt.Sprintf("related[%d]", index), model); err != nil {
			return RelationGraph{}, err
		}
	}

	graph := RelationGraph{
		root:   source.Identity(),
		models: make(map[ir.ModelIdentity]ir.Model, len(related)+1),
		keys:   make(map[ir.ModelIdentity]ir.Field, len(related)+1),
		order:  make([]ir.ModelIdentity, 0, len(related)+1),
	}
	tables := make(map[string]ir.ModelIdentity, len(related)+1)
	graph.tables = tables
	goNames := make(map[struct{ app, name string }]ir.ModelIdentity, len(related)+1)
	hasMany := false
	add := func(snapshot MigrationModel) error {
		hasMany = hasMany || len(snapshot.Model.ManyToMany) != 0
		identity := snapshot.Identity()
		if _, duplicate := graph.models[identity]; duplicate {
			return fmt.Errorf("relation graph repeats model %s.%s", identity.AppLabel, identity.ModelName)
		}
		normalized, err := ir.Normalize(ir.Schema{
			FormatVersion: ir.CurrentFormatVersion, AppLabel: snapshot.AppLabel,
			Models: []ir.Model{snapshot.Model},
		})
		if err != nil {
			return fmt.Errorf("relation graph model %s.%s: %w", identity.AppLabel, identity.ModelName, err)
		}
		model := normalized.Models[0]
		if !reflect.DeepEqual(model, snapshot.Model) {
			return fmt.Errorf("relation graph model %s.%s is not exact normalized IR", identity.AppLabel, identity.ModelName)
		}
		if previous, exists := tables[model.DBTable]; exists {
			return fmt.Errorf("relation graph models %s.%s and %s.%s share table %q", previous.AppLabel, previous.ModelName, identity.AppLabel, identity.ModelName, model.DBTable)
		}
		goIdentity := struct{ app, name string }{snapshot.AppLabel, model.GoName}
		if previous, exists := goNames[goIdentity]; exists {
			return fmt.Errorf("relation graph models %s.%s and %s.%s share Go name %q", previous.AppLabel, previous.ModelName, identity.AppLabel, identity.ModelName, model.GoName)
		}
		var primaryKey ir.Field
		for _, field := range model.Fields {
			if field.PrimaryKey {
				primaryKey = field
			}
		}
		if primaryKey.Kind != ir.FieldAuto || primaryKey.Nullable {
			return fmt.Errorf("relation graph model %s.%s requires a non-null AutoField primary key", identity.AppLabel, identity.ModelName)
		}
		graph.models[identity] = model
		graph.keys[identity] = primaryKey
		graph.order = append(graph.order, identity)
		tables[model.DBTable] = identity
		goNames[goIdentity] = identity
		return nil
	}
	if err := add(source); err != nil {
		return RelationGraph{}, err
	}
	for index, model := range related {
		if index > 0 && !migrationModelIdentityLess(related[index-1].Identity(), model.Identity()) {
			return RelationGraph{}, fmt.Errorf("relation graph targets are not in unique app/model order at %d", index)
		}
		if err := add(model); err != nil {
			return RelationGraph{}, err
		}
	}
	sort.Slice(graph.order, func(left, right int) bool {
		return migrationModelIdentityLess(graph.order[left], graph.order[right])
	})

	automatic := make(map[ir.ModelIdentity]bool)
	for _, identity := range graph.order {
		owner := graph.models[identity]
		for _, field := range owner.ManyToMany {
			if field.Through != nil {
				continue
			}
			expected, err := ir.AutomaticThroughModel(identity.AppLabel, owner, field)
			if err != nil {
				return RelationGraph{}, err
			}
			target := field.StorageThrough(identity).Model
			actual, exists := graph.models[target]
			if automatic[target] || !exists || !actual.Equal(expected) {
				return RelationGraph{}, fmt.Errorf("automatic storage %s.%s is missing, conflicting or not derived from its owner", target.AppLabel, target.ModelName)
			}
			automatic[target] = true
		}
	}
	// Iterative traversal bounds work by vertices and fields, including cycles.
	// Reverse ownership is global to each target model, even when two sources
	// reach that target through different paths or different apps.
	names := make(relationNamespace)
	for _, id := range graph.order {
		if err := names.add(MigrationModel{AppLabel: id.AppLabel, Model: graph.models[id]}); err != nil {
			return RelationGraph{}, err
		}
	}
	visited := map[ir.ModelIdentity]bool{graph.root: true}
	queue := []ir.ModelIdentity{graph.root}
	if reachability == graphWithIncoming || reachability == graphWithOwnedIncoming {
		renamed := map[ir.ModelIdentity]bool{graph.root: true}
		if reachability == graphWithOwnedIncoming {
			for _, field := range source.Model.ManyToMany {
				if field.Through == nil {
					renamed[field.StorageThrough(graph.root).Model] = true
				}
			}
		}
		for _, identity := range graph.order {
			if identity != graph.root && slices.ContainsFunc(References(identity.AppLabel, graph.models[identity]), func(id ir.ModelIdentity) bool { return renamed[id] }) {
				queue = append(queue, identity)
				visited[identity] = true
			}
		}
	}
	if reachability == graphForest {
		queue = append([]ir.ModelIdentity(nil), graph.order...)
		for _, identity := range queue {
			visited[identity] = true
		}
	}
	for position := 0; position < len(queue); position++ {
		identity := queue[position]
		model := graph.models[identity]
		for _, field := range model.Fields {
			if field.Kind != ir.FieldForeignKey {
				continue
			}
			targetIdentity := field.Relation.Target
			_, exists := graph.models[targetIdentity]
			if !exists {
				return RelationGraph{}, fmt.Errorf("relation graph %s.%s.%s has missing target %s.%s", identity.AppLabel, identity.ModelName, field.Name, targetIdentity.AppLabel, targetIdentity.ModelName)
			}
			if !visited[targetIdentity] {
				visited[targetIdentity] = true
				queue = append(queue, targetIdentity)
			}
		}
		for _, field := range model.ManyToMany {
			for _, target := range []ir.ModelIdentity{field.Target, field.StorageThrough(identity).Model} {
				if _, exists := graph.models[target]; !exists {
					return RelationGraph{}, fmt.Errorf("ManyToMany graph has missing model %s.%s", target.AppLabel, target.ModelName)
				}
				if !visited[target] {
					visited[target] = true
					queue = append(queue, target)
				}
			}
		}
	}
	if hasMany {
		schemas := make([]ir.Schema, 0)
		byApp := make(map[string]int)
		for _, identity := range graph.order {
			if automatic[identity] {
				continue
			}
			index, exists := byApp[identity.AppLabel]
			if !exists {
				index = len(schemas)
				byApp[identity.AppLabel] = index
				schemas = append(schemas, ir.Schema{FormatVersion: ir.CurrentFormatVersion, AppLabel: identity.AppLabel})
			}
			schemas[index].Models = append(schemas[index].Models, graph.models[identity])
		}
		if _, err := ir.ResolveManyToMany(schemas...); err != nil {
			return RelationGraph{}, err
		}
	}
	for _, identity := range graph.order {
		if !visited[identity] {
			return RelationGraph{}, fmt.Errorf("relation graph model %s.%s is unreachable from source", identity.AppLabel, identity.ModelName)
		}
	}
	return graph, nil
}

// MigrationGraphPlan owns the chronological graphs and the exact physical
// before/after model inventories for one migration step. Its state is private
// and immutable; operations can share a target without sharing mutable IR.
type MigrationGraphPlan struct {
	initial    RelationGraph
	final      RelationGraph
	operations []RelationGraph
	storage    []ModelChange
	inputs     []TableOrigin
	phases     []CatalogPhase
}

// TableOrigin identifies the physical table backing an operation's Before
// model. CreatedAt is -1 for a table present at the start of its catalog
// phase; identities are checked again after separated SQL. A created table starts
// with InitialFields columns, even if its name changes again in this step.
type TableOrigin struct {
	Name          string
	CreatedAt     int
	InitialFields int
}

// InputTables returns origins in execution order, including reverse plans.
// An operation with no Before model has an empty name.
func (plan MigrationGraphPlan) InputTables() []TableOrigin { return slices.Clone(plan.inputs) }

type graphChange struct {
	app string
	ModelChange
}

// ResolveMigrationGraphPlan checks model continuity within each physical
// history and retains the final obligations of the entire transaction.
// Backend-specific deltas, identifiers, storage limits and physical catalog
// checks are additional requirements. A target is never filled from a future
// operation or from the current application's runtime registry.
func ResolveMigrationGraphPlan(app, name string, unapply bool, intent MigrationIntent) (MigrationGraphPlan, error) {
	if intent.Operations == nil || len(intent.Operations) > migrationGraphMaxModels {
		return MigrationGraphPlan{}, fmt.Errorf("migration graph operation inventory is missing or exceeds its limit")
	}
	if err := scanMigrationGraphIntent(app, name, intent); err != nil {
		return MigrationGraphPlan{}, err
	}
	at, err := catalogChangesByPosition(app, intent)
	if err != nil {
		return MigrationGraphPlan{}, err
	}
	var starts []int
	var typed bool
	for i, op := range intent.Operations {
		typed = typed || op.Kind != MigrationRunSQL
		if i > 0 && (op.SeparatedSQL != intent.Operations[i-1].SeparatedSQL || len(at[i-1]) > 0) {
			starts = append(starts, i)
		}
	}
	if typed && len(starts) != 0 {
		return resolveCatalogPhases(app, unapply, intent, starts, at)
	}
	if len(intent.FinalCatalog) > 0 {
		return MigrationGraphPlan{}, fmt.Errorf("a catalog change requires a boundary with a typed operation")
	}
	return resolveContinuousGraph(app, unapply, intent, 0, len(intent.Operations), nil)
}

func resolveContinuousGraph(app string, unapply bool, intent MigrationIntent, start, total int, catalogChanges *[][]graphChange) (MigrationGraphPlan, error) {
	identity := func(app string, model ir.Model) ir.ModelIdentity {
		return ir.ModelIdentity{AppLabel: app, ModelName: model.Name}
	}
	initial, current := make(map[ir.ModelIdentity]ir.Model), make(map[ir.ModelIdentity]ir.Model)
	scheduled := make(map[ir.ModelIdentity]bool)
	changes := make([][]graphChange, len(intent.Operations))
	plan := MigrationGraphPlan{operations: make([]RelationGraph, len(intent.Operations))}
	for index, operation := range intent.Operations {
		for _, model := range []ir.Model{operation.Before, operation.After} {
			if model.Name == "" && !reflect.DeepEqual(model, ir.Model{}) {
				return MigrationGraphPlan{}, fmt.Errorf("migration model has an invalid zero sentinel")
			}
		}
		owned, err := operation.AutomaticStorageChanges(app)
		if err != nil {
			return MigrationGraphPlan{}, err
		}
		changes[index] = append(changes[index], graphChange{app, ModelChange{Before: operation.Before, After: operation.After}})
		for _, change := range owned {
			changes[index] = append(changes[index], graphChange{app, change})
		}
		if operation.Kind == MigrationRenameModel {
			incoming, err := operation.modelRenameReferences(app, owned)
			if err != nil {
				return MigrationGraphPlan{}, err
			}
			changes[index] = append(changes[index], incoming...)
		}
		if operation.Kind == MigrationRenameField {
			before, after, err := operation.RenamedField(app)
			if err != nil {
				return MigrationGraphPlan{}, err
			}
			if before.Relation != nil {
				root := identity(app, operation.After)
				seen := map[ir.ModelIdentity]bool{root: true}
				// Every explicit through owner is the target of a source FK.
				// The graph validation below binds these models to those fields.
				for _, target := range operation.Targets {
					if target.SourceField.Relation == nil {
						continue
					}
					id := target.SourceField.Relation.Target
					if seen[id] {
						continue
					}
					seen[id] = true
					model := target.TargetModel
					previous, changed := ir.RenameThroughField(model, root, after.Name, before.Name)
					if changed {
						changes[index] = append(changes[index], graphChange{id.AppLabel, ModelChange{Before: previous, After: model}})
					}
				}
			}
		}
		for _, change := range changes[index] {
			if change.Before.Name != "" {
				key := identity(change.app, change.Before)
				if !scheduled[key] {
					initial[key] = change.Before
					current[key] = change.Before
				}
				scheduled[key] = true
			}
			if change.After.Name != "" {
				scheduled[identity(change.app, change.After)] = true
			}
		}
	}

	origins := make(map[string]TableOrigin)
	origin := func(table string) TableOrigin {
		if started, found := origins[table]; found {
			return started
		}
		return TableOrigin{Name: table, CreatedAt: -1}
	}
	plan.inputs = make([]TableOrigin, len(intent.Operations))
	for position, operation := range intent.Operations {
		plan.inputs[position] = origin(operation.Before.DBTable)
		storage, err := operation.StorageChanges(app)
		if err != nil {
			return MigrationGraphPlan{}, err
		}
		for _, change := range storage {
			plan.storage = append(plan.storage, ModelChange{Before: change.Before.Clone(), After: change.After.Clone()})
			before, after := change.Before.DBTable, change.After.DBTable
			if before == after {
				continue
			}
			started := origin(before)
			delete(origins, before)
			if after != "" {
				if before == "" {
					started = TableOrigin{Name: after, CreatedAt: position, InitialFields: len(change.After.Fields)}
				}
				origins[after] = started
			}
		}
	}
	for position, operation := range intent.Operations {
		wantIndex := start + position
		if unapply {
			wantIndex = total - 1 - wantIndex
		}
		if operation.OperationIndex != wantIndex {
			return MigrationGraphPlan{}, fmt.Errorf("migration graph operation index %d differs from %d", operation.OperationIndex, wantIndex)
		}
		graph, err := ResolveMigrationGraph(app, operation)
		if err != nil {
			return MigrationGraphPlan{}, fmt.Errorf("migration graph operation %d: %w", operation.OperationIndex, err)
		}
		plan.operations[position] = graph
		touched := make(map[ir.ModelIdentity]bool)
		for _, change := range changes[position] {
			before, after := identity(change.app, change.Before), identity(change.app, change.After)
			if change.Before.Name != "" {
				actual, exists := current[before]
				if !exists || !actual.Equal(change.Before) {
					return MigrationGraphPlan{}, fmt.Errorf("migration graph model %s.%s has a discontinuous Before snapshot", before.AppLabel, before.ModelName)
				}
				touched[before] = true
			}
			if change.After.Name != "" {
				if change.Before.Name == "" || before != after {
					if _, exists := current[after]; exists {
						return MigrationGraphPlan{}, fmt.Errorf("migration graph creates existing model %s.%s", after.AppLabel, after.ModelName)
					}
				}
				touched[after] = true
			}
		}
		for _, key := range graph.order {
			if touched[key] {
				continue
			}
			model := graph.models[key]
			if actual, exists := current[key]; exists {
				if !actual.Equal(model) {
					return MigrationGraphPlan{}, fmt.Errorf("migration graph target %s.%s differs from its visible historical snapshot", key.AppLabel, key.ModelName)
				}
			} else if scheduled[key] {
				return MigrationGraphPlan{}, fmt.Errorf("migration graph target %s.%s is not yet visible or was removed", key.AppLabel, key.ModelName)
			} else {
				initial[key], current[key] = model, model
			}
		}
		for _, change := range changes[position] {
			if change.Before.Name != "" {
				delete(current, identity(change.app, change.Before))
			}
			if change.After.Name != "" {
				current[identity(change.app, change.After)] = change.After
			}
		}

	}
	var err error
	if plan.initial, err = migrationGraphBoundary(initial); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration graph initial boundary: %w", err)
	}
	if plan.final, err = migrationGraphBoundary(current); err != nil {
		return MigrationGraphPlan{}, fmt.Errorf("migration graph final boundary: %w", err)
	}
	if catalogChanges != nil {
		*catalogChanges = changes
	} else if err := plan.checkFieldNames(changes); err != nil {
		return MigrationGraphPlan{}, err
	}
	return plan, nil
}

func scanMigrationGraphIntent(app, name string, intent MigrationIntent) error {
	budget := irresource.New(irresource.Limits{Fields: migrationGraphMaxFields,
		StringBytes: migrationGraphMaxStringBytes, Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes})
	if err := intent.ChargeFinalCatalog(&budget); err != nil {
		return err
	}
	if err := budget.ConsumeString("transition.app", app); err != nil {
		return err
	}
	if err := budget.ConsumeString("transition.name", name); err != nil {
		return err
	}
	if err := budget.ConsumeNodes("operations", len(intent.Operations)); err != nil {
		return err
	}
	for index, operation := range intent.Operations {
		prefix := fmt.Sprintf("operations[%d]", index)
		if err := migrationsql.Charge(&budget, prefix+".sql", operation.Statements); err != nil {
			return err
		}
		if err := budget.ScanModel(prefix+".before", operation.Before); err != nil {
			return err
		}
		if err := budget.ScanModel(prefix+".after", operation.After); err != nil {
			return err
		}
		changes, err := operation.AutomaticStorageChanges(app)
		if err != nil {
			return err
		}
		for _, change := range changes {
			if err := budget.ScanModel(prefix+".automatic.before", change.Before); err != nil {
				return err
			}
			if err := budget.ScanModel(prefix+".automatic.after", change.After); err != nil {
				return err
			}
		}
		if len(operation.Targets) > migrationGraphMaxFields || len(operation.RelatedModels) >= migrationGraphMaxModels {
			return fmt.Errorf("%s exceeds graph target/model limits", prefix)
		}
		if err := budget.ConsumeNodes(prefix+".targets", len(operation.Targets)); err != nil {
			return err
		}
		for _, target := range operation.Targets {
			if err := budget.ScanField(prefix+".target.source", target.SourceField); err != nil {
				return err
			}
			if err := budget.ScanModel(prefix+".target.model", target.TargetModel); err != nil {
				return err
			}
			if err := budget.ScanField(prefix+".target.key", target.TargetKey); err != nil {
				return err
			}
		}
		if err := budget.ConsumeNodes(prefix+".related_models", len(operation.RelatedModels)); err != nil {
			return err
		}
		for _, model := range operation.RelatedModels {
			if err := scanMigrationGraphModel(&budget, prefix+".related_model", model); err != nil {
				return err
			}
		}
	}
	return nil
}

func migrationGraphBoundary(models map[ir.ModelIdentity]ir.Model) (RelationGraph, error) {
	if len(models) == 0 {
		return RelationGraph{order: []ir.ModelIdentity{}, models: map[ir.ModelIdentity]ir.Model{}, keys: map[ir.ModelIdentity]ir.Field{}}, nil
	}
	if len(models) > migrationGraphMaxNodes {
		return RelationGraph{}, fmt.Errorf("migration graph boundary exceeds %d models", migrationGraphMaxNodes)
	}
	ordered := make([]MigrationModel, 0, len(models))
	for identity, model := range models {
		ordered = append(ordered, MigrationModel{AppLabel: identity.AppLabel, Model: model})
	}
	sort.Slice(ordered, func(left, right int) bool {
		return migrationModelIdentityLess(ordered[left].Identity(), ordered[right].Identity())
	})
	graph, err := newRelationGraph(ordered[0], ordered[1:], graphForest)
	if err != nil {
		return RelationGraph{}, err
	}
	// A compact forest may reference a wide target from many sources. Bound
	// the complete physical binding inventory before a backend clones it.
	budget := irresource.New(irresource.Limits{Fields: migrationGraphMaxFields,
		StringBytes: migrationGraphMaxStringBytes, Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes})
	for _, identity := range graph.order {
		model := graph.models[identity]
		if err := budget.ScanModel("boundary.model", model); err != nil {
			return RelationGraph{}, err
		}
		for _, field := range model.Fields {
			if field.Kind != ir.FieldForeignKey {
				continue
			}
			if err := budget.ScanField("boundary.target.source", field); err != nil {
				return RelationGraph{}, err
			}
			if err := budget.ScanModel("boundary.target.model", graph.models[field.Relation.Target]); err != nil {
				return RelationGraph{}, err
			}
			if err := budget.ScanField("boundary.target.key", graph.keys[field.Relation.Target]); err != nil {
				return RelationGraph{}, err
			}
		}
	}
	return graph, nil
}

func (plan MigrationGraphPlan) InitialModels() []MigrationModel { return plan.initial.Models() }
func (plan MigrationGraphPlan) FinalModels() []MigrationModel   { return plan.final.Models() }
func (plan MigrationGraphPlan) InitialTargets(identity ir.ModelIdentity) ([]MigrationTarget, error) {
	return plan.initial.Targets(identity)
}
func (plan MigrationGraphPlan) FinalTargets(identity ir.ModelIdentity) ([]MigrationTarget, error) {
	return plan.final.Targets(identity)
}
func (plan MigrationGraphPlan) BoundaryTargets(model ir.Model, final bool) ([]MigrationTarget, error) {
	graph := plan.initial
	if final {
		graph = plan.final
	}
	identity, exists := graph.tables[model.DBTable]
	if !exists || !reflect.DeepEqual(graph.models[identity], model) {
		return nil, fmt.Errorf("model %q is not an exact migration graph boundary", model.DBTable)
	}
	return graph.Targets(identity)
}
func (plan MigrationGraphPlan) Operation(position int) (RelationGraph, bool) {
	if position < 0 || position >= len(plan.operations) {
		return RelationGraph{}, false
	}
	return plan.operations[position], true
}

// ResolveMigrationGraph verifies the complete direct bindings and transitive
// metadata of an operation. In forward creation/addition the source boundary
// is After; deletion/removal uses Before. A self target therefore refers to
// that same exact boundary, not to a second snapshot with stale fields.
func ResolveMigrationGraph(app string, operation MigrationOperation) (RelationGraph, error) {
	if operation.Kind == MigrationRunSQL {
		if operation.Statements == nil || len(operation.RelatedModels) != 0 || len(operation.Targets) != 0 ||
			operation.SeparatedSQL && len(operation.Statements) == 0 ||
			!reflect.DeepEqual(operation.Before, ir.Model{}) || !reflect.DeepEqual(operation.After, ir.Model{}) {
			return RelationGraph{}, fmt.Errorf("invalid RunSQL intent")
		}
		if err := migrationsql.Validate(operation.Statements); err != nil {
			return RelationGraph{}, err
		}
		return migrationGraphBoundary(nil)
	}
	if operation.Statements != nil || operation.SeparatedSQL {
		return RelationGraph{}, fmt.Errorf("SQL statements and separated SQL boundaries require a RunSQL operation")
	}
	if operation.Kind == MigrationRunData {
		if !reflect.DeepEqual(operation.Before, ir.Model{}) || !reflect.DeepEqual(operation.After, ir.Model{}) || len(operation.Targets) != 0 {
			return RelationGraph{}, fmt.Errorf("data migration cannot carry a schema delta")
		}
		if len(operation.RelatedModels) > migrationGraphMaxModels {
			return RelationGraph{}, fmt.Errorf("data migration model scope exceeds its resource limit")
		}
		models := make(map[ir.ModelIdentity]ir.Model, len(operation.RelatedModels))
		for i, model := range operation.RelatedModels {
			key := model.Identity()
			if i > 0 && !migrationModelIdentityLess(operation.RelatedModels[i-1].Identity(), key) {
				return RelationGraph{}, fmt.Errorf("data migration models must have unique, ordered identities")
			}
			models[key] = model.Model
		}
		return migrationGraphBoundary(models)
	}
	source := operation.After
	if operation.Kind == MigrationDeleteModel || operation.Kind == MigrationRemoveField || operation.Kind == MigrationAlterManyToMany && len(operation.Before.ManyToMany) > len(operation.After.ManyToMany) {
		source = operation.Before
	}
	if len(operation.Targets) > migrationGraphMaxFields || len(operation.RelatedModels) >= migrationGraphMaxModels {
		return RelationGraph{}, fmt.Errorf("relation operation graph exceeds its target/model limit")
	}
	budget := irresource.New(irresource.Limits{
		Fields: migrationGraphMaxFields, StringBytes: migrationGraphMaxStringBytes,
		Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes,
	})
	root := MigrationModel{AppLabel: app, Model: source}
	if err := scanMigrationGraphModel(&budget, "source", root); err != nil {
		return RelationGraph{}, err
	}
	for index, target := range operation.Targets {
		prefix := fmt.Sprintf("targets[%d]", index)
		if err := budget.ScanField(prefix+".source", target.SourceField); err != nil {
			return RelationGraph{}, err
		}
		if err := budget.ScanModel(prefix+".model", target.TargetModel); err != nil {
			return RelationGraph{}, err
		}
		if err := budget.ScanField(prefix+".key", target.TargetKey); err != nil {
			return RelationGraph{}, err
		}
	}
	for index, model := range operation.RelatedModels {
		if err := scanMigrationGraphModel(&budget, fmt.Sprintf("related[%d]", index), model); err != nil {
			return RelationGraph{}, err
		}
	}

	models := map[ir.ModelIdentity]ir.Model{root.Identity(): source}
	position := 0
	for _, field := range source.Fields {
		if field.Kind != ir.FieldForeignKey {
			continue
		}
		if field.Relation == nil || position >= len(operation.Targets) {
			return RelationGraph{}, fmt.Errorf("relation operation lacks target for source field %q", field.Name)
		}
		target := operation.Targets[position]
		if !reflect.DeepEqual(target.SourceField, field) || target.TargetModel.Name != field.Relation.Target.ModelName {
			return RelationGraph{}, fmt.Errorf("relation operation target %d differs from its source field", position)
		}
		identity := field.Relation.Target
		if previous, exists := models[identity]; exists && !reflect.DeepEqual(previous, target.TargetModel) {
			return RelationGraph{}, fmt.Errorf("relation operation has conflicting snapshots for %s.%s", identity.AppLabel, identity.ModelName)
		}
		models[identity] = target.TargetModel
		position++
	}
	if position != len(operation.Targets) {
		return RelationGraph{}, fmt.Errorf("relation operation carries targets without matching source fields")
	}
	for index, model := range operation.RelatedModels {
		identity := model.Identity()
		if index > 0 && !migrationModelIdentityLess(operation.RelatedModels[index-1].Identity(), identity) {
			return RelationGraph{}, fmt.Errorf("transitive relation models are not in unique app/model order")
		}
		if _, exists := models[identity]; exists {
			return RelationGraph{}, fmt.Errorf("transitive relation model %s.%s duplicates an existing vertex", identity.AppLabel, identity.ModelName)
		}
		models[identity] = model.Model
	}
	related := make([]MigrationModel, 0, len(models)-1)
	for identity, model := range models {
		if identity != root.Identity() {
			related = append(related, MigrationModel{AppLabel: identity.AppLabel, Model: model})
		}
	}
	sort.Slice(related, func(left, right int) bool {
		return migrationModelIdentityLess(related[left].Identity(), related[right].Identity())
	})
	reachability := graphFromSource
	if operation.Kind == MigrationRenameModel {
		if err := budget.ScanModel("rename.before", operation.Before); err != nil {
			return RelationGraph{}, err
		}
		if _, err := NewModelRename(app, operation.Before, operation.After); err != nil {
			return RelationGraph{}, err
		}
		reachability = graphWithOwnedIncoming
	}
	if operation.Kind == MigrationRenameField {
		before, _, err := operation.RenamedField(app)
		if err != nil {
			return RelationGraph{}, err
		}
		if before.PrimaryKey {
			reachability = graphWithIncoming
		}
	}
	graph, err := newRelationGraph(root, related, reachability)
	if err != nil {
		return RelationGraph{}, err
	}
	for _, target := range operation.Targets {
		if !reflect.DeepEqual(target.TargetKey, graph.keys[target.SourceField.Relation.Target]) {
			return RelationGraph{}, fmt.Errorf("relation operation target key is not the exact historical AutoField")
		}
	}
	return graph, nil
}

func scanMigrationGraphModel(budget *irresource.Budget, path string, model MigrationModel) error {
	if err := budget.ConsumeString(path+".app", model.AppLabel); err != nil {
		return err
	}
	return budget.ScanModel(path+".model", model.Model)
}

func migrationModelIdentityLess(left, right ir.ModelIdentity) bool {
	if left.AppLabel != right.AppLabel {
		return left.AppLabel < right.AppLabel
	}
	return left.ModelName < right.ModelName
}

func (graph RelationGraph) Root() ir.ModelIdentity { return graph.root }

func (graph RelationGraph) Model(identity ir.ModelIdentity) (ir.Model, bool) {
	model, exists := graph.models[identity]
	if !exists {
		return ir.Model{}, false
	}
	return cloneIntentModel(model), true
}

// Models returns every vertex, including the source, in app/model order.
func (graph RelationGraph) Models() []MigrationModel {
	if graph.order == nil {
		return nil
	}
	models := make([]MigrationModel, len(graph.order))
	for index, identity := range graph.order {
		models[index] = MigrationModel{AppLabel: identity.AppLabel, Model: cloneIntentModel(graph.models[identity])}
	}
	return models
}

// Targets resolves the complete field-ordered relation bindings of a graph
// vertex. Count the expanded payload before cloning, so a compact graph cannot
// amplify into an unbounded set of repeated target model snapshots.
func (graph RelationGraph) Targets(identity ir.ModelIdentity) ([]MigrationTarget, error) {
	model, exists := graph.models[identity]
	if !exists {
		return nil, fmt.Errorf("relation graph has no model %s.%s", identity.AppLabel, identity.ModelName)
	}
	budget := irresource.New(irresource.Limits{
		Fields: migrationGraphMaxFields, StringBytes: migrationGraphMaxStringBytes,
		Nodes: migrationGraphMaxNodes, Bytes: migrationGraphMaxBytes,
	})
	count := 0
	for _, field := range model.Fields {
		if field.Kind != ir.FieldForeignKey {
			continue
		}
		prefix := fmt.Sprintf("targets[%d]", count)
		if err := budget.ScanField(prefix+".source", field); err != nil {
			return nil, err
		}
		if err := budget.ScanModel(prefix+".model", graph.models[field.Relation.Target]); err != nil {
			return nil, err
		}
		if err := budget.ScanField(prefix+".key", graph.keys[field.Relation.Target]); err != nil {
			return nil, err
		}
		count++
	}
	targets := make([]MigrationTarget, 0, count)
	for _, field := range model.Fields {
		if field.Kind == ir.FieldForeignKey {
			targets = append(targets, MigrationTarget{
				SourceField: field.Clone(), TargetModel: cloneIntentModel(graph.models[field.Relation.Target]),
				TargetKey: graph.keys[field.Relation.Target].Clone(),
			})
		}
	}
	return targets, nil
}
