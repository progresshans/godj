package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sort"

	"github.com/progresshans/godj/internal/identifiers"
	"github.com/progresshans/godj/internal/irresource"
	"github.com/progresshans/godj/internal/migrationgraph"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/schema/ir"
)

type stateRequestKind uint8

const (
	stateRequestEmpty stateRequestKind = iota + 1
	stateRequestLatest
	stateRequestBefore
	stateRequestAfter
	stateRequestApplied
)

// StateRequest is an immutable tagged request for a historical ProjectState.
// Construct requests with the functions below; the zero value is deliberately
// invalid so an explicit empty state cannot be confused with the latest state.
type StateRequest struct {
	kind    stateRequestKind
	targets []MigrationKey
	applied AppliedState
}

// EmptyStateRequest requests the explicit empty historical state.
func EmptyStateRequest() StateRequest {
	return StateRequest{kind: stateRequestEmpty}
}

// LatestStateRequest requests the union of every same-app leaf closure.
func LatestStateRequest() StateRequest {
	return StateRequest{kind: stateRequestLatest}
}

// BeforeStateRequest requests the dependency closure immediately before all
// named targets. The target order is copied and controls independent-branch
// replay order; every explicitly named target is excluded from the replay.
func BeforeStateRequest(first MigrationKey, rest ...MigrationKey) StateRequest {
	return targetStateRequest(stateRequestBefore, first, rest)
}

// AfterStateRequest requests the union of the named target closures, including
// the targets. The target order is copied and shared dependencies replay once.
func AfterStateRequest(first MigrationKey, rest ...MigrationKey) StateRequest {
	return targetStateRequest(stateRequestAfter, first, rest)
}

func targetStateRequest(kind stateRequestKind, first MigrationKey, rest []MigrationKey) StateRequest {
	targets := make([]MigrationKey, 1, len(rest)+1)
	targets[0] = first
	targets = append(targets, rest...)
	return StateRequest{kind: kind, targets: targets}
}

// AppliedStateRequest requests the state represented by a durable applied
// history snapshot. Known nodes replay in canonical full-forward order;
// unknown valid identities remain part of the snapshot but create no schema.
func AppliedStateRequest(applied AppliedState) StateRequest {
	return StateRequest{
		kind:    stateRequestApplied,
		applied: AppliedState{keys: cloneAppliedKeys(applied.keys)},
	}
}

// StateReconstructor owns the same immutable, relation-capable historical core
// used by the loaded migration lifecycle. Its zero value is equivalent to
// NewStateReconstructor() and is safe for repeated and concurrent Reconstruct
// calls.
type StateReconstructor struct {
	core        loadedStateReconstructor
	initialized bool
}

// NewStateReconstructor validates the complete relation chronology and
// forward/reverse readiness before publishing an immutable definition
// snapshot. Unsupported or nil sealed operations fail closed rather than
// retaining an alias to caller-owned state.
func NewStateReconstructor(migrations ...Migration) (StateReconstructor, error) {
	core, err := newLoadedStateReconstructor(migrations)
	if err != nil {
		return StateReconstructor{}, err
	}
	return StateReconstructor{core: core, initialized: true}, nil
}

// Reconstruct replays only in-memory state transitions. It performs no
// backend, recorder, SQL, or other I/O and returns a fresh ProjectState.
func (r StateReconstructor) Reconstruct(request StateRequest) (ProjectState, error) {
	core, err := r.currentCore()
	if err != nil {
		return EmptyProjectState(), err
	}
	return core.Reconstruct(request)
}

func (r StateReconstructor) currentCore() (loadedStateReconstructor, error) {
	if r.initialized {
		return r.core, nil
	}
	// Construct a fresh empty immutable core instead of mutating the zero value.
	// Concurrent calls therefore remain pure and race-free.
	return newLoadedStateReconstructor(nil)
}

func validateStateRequest(request StateRequest) ([]MigrationKey, AppliedState, error) {
	switch request.kind {
	case stateRequestEmpty, stateRequestLatest:
		if request.targets != nil || request.applied.keys != nil {
			return nil, AppliedState{}, invalidStateRequest(MigrationKey{})
		}
		return nil, AppliedState{}, nil
	case stateRequestBefore, stateRequestAfter:
		if len(request.targets) == 0 || request.applied.keys != nil {
			return nil, AppliedState{}, invalidStateRequest(MigrationKey{})
		}
		targets := append([]MigrationKey(nil), request.targets...)
		for _, key := range targets {
			if err := validateTarget(NamedTarget(key)); err != nil {
				return nil, AppliedState{}, err
			}
		}
		return targets, AppliedState{}, nil
	case stateRequestApplied:
		if request.targets != nil || request.applied.keys == nil {
			return nil, AppliedState{}, invalidStateRequest(MigrationKey{})
		}
		keys := make([]MigrationKey, 0, len(request.applied.keys))
		for key := range request.applied.keys {
			keys = append(keys, key)
		}
		applied, err := NewAppliedState(keys...)
		if err != nil {
			return nil, AppliedState{}, err
		}
		return nil, applied, nil
	default:
		return nil, AppliedState{}, invalidStateRequest(MigrationKey{})
	}
}

func invalidStateRequest(node MigrationKey) error {
	return newPlanningError(CategoryPlan, CodeInvalidTarget, node, MigrationKey{}, nil)
}

// targetProjection asks Planner for each closure independently. Passing every
// target to a single Plan call would use Planner's sequential target semantics:
// a later already-applied ancestor can intentionally roll descendants back.
// Historical reconstruction instead takes a caller-ordered closure union.
func historicalTargetProjection(planner Planner, targets []MigrationKey) ([]PlanStep, error) {
	seen := make(map[MigrationKey]struct{})
	steps := make([]PlanStep, 0)
	for _, target := range targets {
		closure, err := planner.Plan(AppliedState{}, NamedTarget(target))
		if err != nil {
			return nil, err
		}
		for _, step := range closure {
			if step.Direction != DirectionForward {
				return nil, migrationError(
					CategoryState,
					CodeInvalidState,
					step.Direction,
					Migration{App: step.Key.App, Name: step.Key.Name},
					NoOperation,
					"",
					errors.New("historical projection contains a non-forward step"),
				)
			}
			if _, exists := seen[step.Key]; exists {
				continue
			}
			seen[step.Key] = struct{}{}
			steps = append(steps, step)
		}
	}
	return steps, nil
}

func withoutExplicitTargets(steps []PlanStep, targets []MigrationKey) []PlanStep {
	excluded := make(map[MigrationKey]struct{}, len(targets))
	for _, target := range targets {
		excluded[target] = struct{}{}
	}
	filtered := make([]PlanStep, 0, len(steps))
	for _, step := range steps {
		if _, exists := excluded[step.Key]; !exists {
			filtered = append(filtered, step)
		}
	}
	return filtered
}

func onlyAppliedSteps(steps []PlanStep, applied AppliedState) []PlanStep {
	filtered := make([]PlanStep, 0, len(steps))
	for _, step := range steps {
		if _, exists := applied.keys[step.Key]; exists {
			filtered = append(filtered, step)
		}
	}
	return filtered
}

func cloneReconstructorOperation(operation Operation) (Operation, string, bool) {
	switch operation := cloneMigrationOperation(operation).(type) {
	case CreateModel, DeleteModel, RenameModel, AddField, RemoveField, AlterField, AddConstraint, RemoveConstraint, AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany, RunData, RunSQL, RenameField, SeparateDatabaseAndState:
		return operation, operation.Kind(), true
	default:
		return nil, "", false
	}
}

func invalidReconstructorOperation(migration Migration, index int, kind string, cause error) error {
	return migrationError(
		CategoryState,
		CodeInvalidState,
		DirectionForward,
		migration,
		index,
		kind,
		cause,
	)
}

// loadedStateReconstructor is the single relation-capable historical state
// engine shared by the public reconstruction API and loaded lifecycle. Its
// constructor snapshots and validates the exact visible full DAG before this
// value can be published through either boundary.
type loadedStateReconstructor struct {
	planner           Planner
	definitions       map[MigrationKey]Migration
	modelEvents       map[loadedModelIdentity][]loadedModelEvent
	hasModelDeletions bool
	automaticCreators map[loadedModelIdentity][]loadedModelEvent
	declarations      []loadedRelationDeclaration
	ancestors         loadedAncestorIndex
}

type loadedAncestorIndex struct {
	positions map[MigrationKey]int
	sets      [][]uint64
}

type loadedModelIdentity struct {
	app   string
	model string
}

type loadedModelEvent struct {
	key            MigrationKey
	operationIndex int
	deleted        bool
}

type loadedRelationDeclaration struct {
	manyTarget     *ir.ModelIdentity
	manyName       string
	key            MigrationKey
	operationIndex int
	operationKind  string
	source         loadedModelIdentity
	field          ir.Field
}

// loadedRelationTargetView borrows immutable values from the sealed
// definition and loaded-state builder. It exists so the complete backend
// intent can be resource-counted before any of its model snapshots are
// cloned.
type loadedRelationTargetView struct {
	sourceFieldName  string
	targetModel      ir.Model
	targetPrimaryKey ir.Field
}

type loadedOperationView struct {
	index         int
	intentIndex   int
	separatedSQL  bool
	operation     Operation
	appLabel      string
	before        ir.Model
	beforeExists  bool
	after         ir.Model
	afterExists   bool
	sourceFields  []ir.Field
	targets       []loadedRelationTargetView
	relatedModels []migrationgraph.MigrationModel
}

// loadedStateBuilder is the private, loader-authorized historical state. It
// mutates owned clones in place so readiness and reconstruction are linear in
// the accepted definition payload instead of repeatedly cloning the whole
// growing ProjectState for every AddField operation.
type loadedStateBuilder struct {
	apps          map[string]*loadedStateApp
	relationCount uint64
	manyCount     uint64
	reverse       map[loadedModelIdentity]map[string]loadedReverseOwner
	incoming      map[loadedModelIdentity]map[loadedReverseOwner]struct{}
}

type loadedStateApp struct {
	models   map[string]*loadedStateModel
	order    []string
	goNames  map[string]string
	dbTables map[string]string
}

type loadedStateModel struct {
	value      ir.Model
	primaryKey ir.Field
	fieldNames map[string]int
	goNames    map[string]string
	columns    map[string]string
}

type loadedReverseOwner struct {
	source loadedModelIdentity
	field  string
}

type loadedRelationRequirements uint32

const (
	loadedRequiresCreateModelForeignKeys loadedRelationRequirements = 1 << iota
	loadedRequiresAddNullableForeignKey
	loadedRequiresAddRequiredForeignKeyToEmptyTable
	loadedRequiresRemoveForeignKey
	loadedRequiresAlterFieldChoices
	loadedRequiresAlterFieldStringSemantics
	loadedRequiresAlterFieldBlank
	loadedRequiresAlterFieldDecimalPrecision
	loadedRequiresUniqueConstraints
	loadedRequiresAlterFieldRelation
	loadedRequiresExplicitManyToMany
	loadedRequiresAutomaticManyToMany
	loadedRequiresColumnIndexes
	loadedRequiresAlterFieldInputPolicy
	loadedRequiresAlterFieldNullability
	loadedRequiresHistoricalData
	loadedRequiresRenameField
	loadedRequiresDeleteModel
	loadedRequiresRenameModel
	loadedRequiresRunSQL
	loadedRequiresCatalogCheckpoints
)

const (
	loadedDerivedIntentMaxOperations     = 2_048
	loadedDerivedIntentMaxFields         = 2_048
	loadedDerivedIntentMaxTargets        = 2_048
	loadedDerivedIntentMaxStringBytes    = 1 << 20
	loadedDerivedIntentMaxAggregateBytes = 16 << 20
	loadedDerivedIntentMaxNodes          = 262_144
)

type loadedDerivedIntentBudget struct {
	irresource.Budget
}

type loadedRelationOperationKind uint8

const (
	loadedRelationCreateModel loadedRelationOperationKind = iota + 1
	loadedRelationDeleteModel
	loadedRelationAddField
	loadedRelationRemoveField
	loadedRelationAlterField
	loadedRelationAddConstraint
	loadedRelationRemoveConstraint
	loadedRelationAlterManyToMany
	loadedRunData
	loadedRenameField
	loadedRenameModel
	loadedRunSQL
)

type loadedRelationIntent struct {
	operations   []loadedRelationOperation
	finalCatalog []migrationgraph.CatalogChange
}

type loadedRelationOperation struct {
	data           *RunData
	statements     []SQLStatement
	separatedSQL   bool
	operationIndex int
	kind           loadedRelationOperationKind
	before         ir.Model
	after          ir.Model
	targets        []loadedRelationBackendTarget
	relatedModels  []migrationgraph.MigrationModel
}

type loadedRelationBackendTarget struct {
	sourceField ir.Field
	targetModel ir.Model
	targetKey   ir.Field
}

type loadedPlanStep struct {
	step          PlanStep
	requirements  loadedRelationRequirements
	seal          [sha256.Size]byte
	historyDigest string
}

type loadedMaterializedStep struct {
	prepared       preparedPlanStep
	execution      []loadedOperationView
	intent         loadedRelationIntent
	requirements   loadedRelationRequirements
	stateUnchanged bool
	seal           [sha256.Size]byte
}

type loadedStepSealPayload struct {
	Direction    Direction                      `json:"direction"`
	App          string                         `json:"app"`
	Migration    string                         `json:"migration"`
	BeforeFormat int                            `json:"before_format"`
	AfterFormat  int                            `json:"after_format"`
	Operations   []loadedRelationOperationSeal  `json:"operations"`
	FinalCatalog []migrationgraph.CatalogChange `json:"final_catalog,omitempty"`
}

type loadedRelationOperationSeal struct {
	Data           *RunData                        `json:"data,omitempty"`
	Statements     []SQLStatement                  `json:"statements,omitempty"`
	SeparatedSQL   bool                            `json:"separated_sql,omitempty"`
	OperationIndex int                             `json:"operation_index"`
	Kind           loadedRelationOperationKind     `json:"kind"`
	Before         ir.Model                        `json:"before"`
	After          ir.Model                        `json:"after"`
	Targets        []loadedRelationTargetSeal      `json:"targets"`
	RelatedModels  []migrationgraph.MigrationModel `json:"related_models"`
}

type loadedRelationTargetSeal struct {
	SourceField ir.Field `json:"source_field"`
	TargetModel ir.Model `json:"target_model"`
	TargetKey   ir.Field `json:"target_key"`
}

func newLoadedStateBuilder() *loadedStateBuilder {
	return &loadedStateBuilder{
		apps:     make(map[string]*loadedStateApp),
		reverse:  make(map[loadedModelIdentity]map[string]loadedReverseOwner),
		incoming: make(map[loadedModelIdentity]map[loadedReverseOwner]struct{}),
	}
}

func (builder *loadedStateBuilder) clone() *loadedStateBuilder {
	if builder == nil {
		return newLoadedStateBuilder()
	}
	cloned := newLoadedStateBuilder()
	cloned.relationCount = builder.relationCount
	cloned.manyCount = builder.manyCount
	for appLabel, app := range builder.apps {
		clonedApp := &loadedStateApp{
			models:   make(map[string]*loadedStateModel, len(app.models)),
			order:    append([]string(nil), app.order...),
			goNames:  make(map[string]string, len(app.goNames)),
			dbTables: make(map[string]string, len(app.dbTables)),
		}
		for modelName, model := range app.models {
			clonedApp.models[modelName] = newLoadedStateModel(model.value, model.primaryKey)
		}
		for name, modelName := range app.goNames {
			clonedApp.goNames[name] = modelName
		}
		for table, modelName := range app.dbTables {
			clonedApp.dbTables[table] = modelName
		}
		cloned.apps[appLabel] = clonedApp
	}
	for target, owners := range builder.reverse {
		clonedOwners := make(map[string]loadedReverseOwner, len(owners))
		for name, owner := range owners {
			clonedOwners[name] = owner
		}
		cloned.reverse[target] = clonedOwners
	}
	for target, owners := range builder.incoming {
		clonedOwners := make(map[loadedReverseOwner]struct{}, len(owners))
		for owner := range owners {
			clonedOwners[owner] = struct{}{}
		}
		cloned.incoming[target] = clonedOwners
	}
	return cloned
}

func (builder *loadedStateBuilder) model(identity loadedModelIdentity) (*loadedStateModel, bool) {
	app, exists := builder.apps[identity.app]
	if !exists {
		return nil, false
	}
	model, exists := app.models[identity.model]
	return model, exists
}

func (builder *loadedStateBuilder) projectState() (ProjectState, error) {
	state := ProjectState{formatVersion: StateFormatVersion, apps: make(map[string]ir.Schema, len(builder.apps))}
	for appLabel, app := range builder.apps {
		schema := ir.Schema{
			FormatVersion: ir.CurrentFormatVersion,
			AppLabel:      appLabel,
			Models:        make([]ir.Model, 0, len(app.order)),
		}
		for _, modelName := range app.order {
			model, exists := app.models[modelName]
			if !exists {
				return ProjectState{}, fmt.Errorf("loaded model order contains missing model %s.%s", appLabel, modelName)
			}
			// Normalize clones its input before validating it, so these borrowed
			// model views never escape the builder.
			schema.Models = append(schema.Models, model.value)
		}
		normalized, err := ir.Normalize(schema)
		if err != nil {
			return ProjectState{}, fmt.Errorf("normalize loaded project app %s: %w", appLabel, err)
		}
		if !reflect.DeepEqual(normalized, schema) {
			return ProjectState{}, fmt.Errorf("loaded project app %s is not normalized", appLabel)
		}
		// normalized is already an owned, validated deep snapshot. Re-running
		// ProjectState.validate or cloning it here would normalize and copy the
		// entire accumulated state again at every migration boundary.
		state.apps[appLabel] = normalized
	}
	return state, nil
}

func (builder *loadedStateBuilder) empty() bool {
	return len(builder.apps) == 0 && builder.relationCount == 0 && builder.manyCount == 0 && len(builder.reverse) == 0 && len(builder.incoming) == 0
}

func newLoadedStateReconstructor(
	definitions []Migration,
) (loadedStateReconstructor, error) {
	return newLoadedStateReconstructorContext(context.Background(), definitions)
}

func newLoadedStateReconstructorContext(
	ctx context.Context,
	definitions []Migration,
) (loadedStateReconstructor, error) {
	if ctx == nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, errors.New("context is nil"))
	}
	if err := ctx.Err(); err != nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, err)
	}
	if err := validateLoadedDefinitionResources(definitions); err != nil {
		return loadedStateReconstructor{}, err
	}
	if err := ctx.Err(); err != nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, err)
	}
	planner, err := NewPlanner(definitions...)
	if err != nil {
		return loadedStateReconstructor{}, err
	}
	return buildLoadedStateReconstructor(ctx, definitions, planner)
}

// buildLoadedStateReconstructor consumes resource-checked definitions and their
// immutable graph. Loaded lifecycles borrow both from the loader publication;
// the raw constructor above prepares them at its own input boundary.
func buildLoadedStateReconstructor(ctx context.Context, definitions []Migration, planner Planner) (loadedStateReconstructor, error) {
	if err := ctx.Err(); err != nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, err)
	}

	cloned, err := cloneLoadedReconstructorDefinitions(planner.graph, definitions)
	if err != nil {
		return loadedStateReconstructor{}, err
	}
	if err := ctx.Err(); err != nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, err)
	}

	stateDefinitions, sourceIndices := separatedStateDefinitions(cloned)
	reconstructor := loadedStateReconstructor{planner: planner, definitions: stateDefinitions}
	reconstructor.ancestors = newLoadedAncestorIndex(planner.graph)
	steps, err := reconstructor.fullForwardProjection()
	if err != nil {
		return loadedStateReconstructor{}, err
	}
	reconstructor.modelEvents, reconstructor.declarations, reconstructor.hasModelDeletions = collectLoadedStateGraph(steps, stateDefinitions)
	reconstructor.automaticCreators = collectAutomaticCreators(planner.graph, stateDefinitions)
	if err := reconstructor.validateChronology(); err != nil {
		return loadedStateReconstructor{}, separatedSourceError(err, sourceIndices)
	}
	if err := ctx.Err(); err != nil {
		return loadedStateReconstructor{}, executionContextError(PlanStep{}, err)
	}
	if err := reconstructor.validateReadiness(ctx, steps); err != nil {
		return loadedStateReconstructor{}, separatedSourceError(err, sourceIndices)
	}
	reconstructor.definitions = cloned
	return reconstructor, nil
}

func cloneLoadedReconstructorDefinitions(graph *plannerGraph, definitions []Migration) (map[MigrationKey]Migration, error) {
	byKey := make(map[MigrationKey]Migration, len(definitions))
	for index := range definitions {
		byKey[definitions[index].Key()] = definitions[index]
	}
	cloned := make(map[MigrationKey]Migration, len(definitions))
	for _, key := range graph.nodes {
		definition := byKey[key]
		snapshot := Migration{
			App: definition.App, Name: definition.Name,
			Dependencies: append([]MigrationKey(nil), definition.Dependencies...),
			Operations:   make([]Operation, len(definition.Operations)),
		}
		for index, operation := range definition.Operations {
			if isNilOperation(operation) {
				return nil, invalidReconstructorOperation(definition, index, "", errors.New("operation is nil"))
			}
			copy, kind, supported := cloneReconstructorOperation(operation)
			if !supported {
				return nil, invalidReconstructorOperation(definition, index, "", fmt.Errorf("operation type %T is not supported by state reconstruction", operation))
			}
			if copy.App() != definition.App {
				return nil, invalidReconstructorOperation(definition, index, kind, fmt.Errorf("operation app %q does not match migration app %q", copy.App(), definition.App))
			}
			snapshot.Operations[index] = copy
		}
		cloned[key] = snapshot
	}
	return cloned, nil
}

func collectLoadedStateGraph(
	steps []PlanStep,
	definitions map[MigrationKey]Migration,
) (map[loadedModelIdentity][]loadedModelEvent, []loadedRelationDeclaration, bool) {
	events := make(map[loadedModelIdentity][]loadedModelEvent)
	declarations := make([]loadedRelationDeclaration, 0)
	hasDeletes := false
	for _, step := range steps {
		key := step.Key
		definition := definitions[key]
		for index, operation := range definition.Operations {
			switch value := operation.(type) {
			case RenameModel:
				old := loadedModelIdentity{app: value.AppLabel, model: value.Before.Name}
				next := loadedModelIdentity{app: value.AppLabel, model: value.After.Name}
				events[old] = append(events[old], loadedModelEvent{key: key, operationIndex: index, deleted: true})
				events[next] = append(events[next], loadedModelEvent{key: key, operationIndex: index})
				hasDeletes = true
			case DeleteModel:
				identity := loadedModelIdentity{app: value.AppLabel, model: value.Model.Name}
				events[identity] = append(events[identity], loadedModelEvent{key: key, operationIndex: index, deleted: true})
				hasDeletes = true
			case CreateModel:
				identity := loadedModelIdentity{app: value.AppLabel, model: value.Model.Name}
				events[identity] = append(events[identity], loadedModelEvent{key: key, operationIndex: index})
				for _, field := range value.Model.ManyToMany {
					targets := []ir.ModelIdentity{field.Target}
					if field.Through != nil {
						targets = append(targets, field.Through.Model)
					}
					for _, target := range targets {
						declarations = append(declarations, loadedRelationDeclaration{key: key, operationIndex: index, operationKind: value.Kind(), source: identity, manyName: field.Name, manyTarget: &target})
					}
				}
				for _, field := range value.Model.Fields {
					if fieldContainsRelation(field) {
						declarations = append(declarations, loadedRelationDeclaration{key: key, operationIndex: index, operationKind: value.Kind(), source: identity, field: field.Clone()})
					}
				}
			case AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany:
				app, name := operationSourceModel(operation)
				var field ir.ManyToManyField
				switch op := operation.(type) {
				case AddManyToMany:
					field = op.Field
				case RemoveManyToMany:
					field = op.Field
				case RenameManyToMany:
					field = op.Before
				case AlterManyToMany:
					field = op.Before
				}
				targets := []ir.ModelIdentity{field.Target}
				if field.Through != nil {
					targets = append(targets, field.Through.Model)
				}
				for _, target := range targets {
					declarations = append(declarations, loadedRelationDeclaration{key: key, operationIndex: index, operationKind: operation.Kind(), source: loadedModelIdentity{app: app, model: name}, manyName: field.Name, manyTarget: &target})
				}
			case AddField:
				if fieldContainsRelation(value.Field) {
					declarations = append(declarations, loadedRelationDeclaration{key: key, operationIndex: index, operationKind: value.Kind(), source: loadedModelIdentity{app: value.AppLabel, model: value.ModelName}, field: value.Field.Clone()})
				}
			case RemoveField:
				if fieldContainsRelation(value.Field) {
					declarations = append(declarations, loadedRelationDeclaration{key: key, operationIndex: index, operationKind: value.Kind(), source: loadedModelIdentity{app: value.AppLabel, model: value.ModelName}, field: value.Field.Clone()})
				}
			}
		}
	}
	sort.Slice(declarations, func(left, right int) bool { return loadedDeclarationLess(declarations[left], declarations[right]) })
	return events, declarations, hasDeletes
}

func loadedDeclarationLess(left, right loadedRelationDeclaration) bool {
	if left.key != right.key {
		return migrationKeyLess(left.key, right.key)
	}
	if left.operationIndex != right.operationIndex {
		return left.operationIndex < right.operationIndex
	}
	if left.source != right.source {
		if left.source.app != right.source.app {
			return left.source.app < right.source.app
		}
		return left.source.model < right.source.model
	}
	if left.manyTarget != nil && right.manyTarget != nil {
		if left.manyName != right.manyName {
			return left.manyName < right.manyName
		}
		return loadedIdentityLess(loadedModelIdentity{app: left.manyTarget.AppLabel, model: left.manyTarget.ModelName}, loadedModelIdentity{app: right.manyTarget.AppLabel, model: right.manyTarget.ModelName})
	}
	return left.field.Name < right.field.Name
}

func (r loadedStateReconstructor) validateChronology() error {
	if err := r.validateModelLifetimes(); err != nil {
		return err
	}
	for _, declaration := range r.declarations {
		if declaration.field.Relation == nil && declaration.manyTarget == nil {
			continue
		}
		sourceCreator, found := r.creatorAt(declaration.source, declaration)
		if !found {
			return r.declarationError(declaration, fmt.Errorf("source model %s.%s requires exactly one historical creator", declaration.source.app, declaration.source.model))
		}
		sourceOwnedByCreate := declaration.operationKind == (CreateModel{}).Kind() &&
			sourceCreator.key == declaration.key && sourceCreator.operationIndex == declaration.operationIndex
		if !sourceOwnedByCreate && !r.creatorVisibleBefore(sourceCreator, declaration) {
			if sourceCreator.key == declaration.key {
				return r.declarationError(declaration, fmt.Errorf("source model %s.%s is created later in the same migration", declaration.source.app, declaration.source.model))
			}
			return r.declarationError(declaration, fmt.Errorf("source creator %s.%s is not dependency ancestry of the relation migration", sourceCreator.key.App, sourceCreator.key.Name))
		}
		var targetIR ir.ModelIdentity
		if declaration.manyTarget != nil {
			targetIR = *declaration.manyTarget
		} else {
			targetIR = declaration.field.Relation.Target
		}
		target := loadedModelIdentity{app: targetIR.AppLabel, model: targetIR.ModelName}
		if len(r.modelEvents[target]) == 0 && len(r.automaticCreators[target]) != 0 {
			visible := false
			for _, creator := range r.automaticCreators[target] {
				if r.creatorVisibleBefore(creator, declaration) || sourceOwnedByCreate && creator.key == declaration.key && creator.operationIndex == declaration.operationIndex {
					visible = true
					break
				}
			}
			if !visible {
				return r.declarationError(declaration, fmt.Errorf("automatic target %s.%s has no visible declaration authority", target.app, target.model))
			}
			continue
		}
		creator, found := r.creatorAt(target, declaration)
		if !found {
			return r.declarationError(declaration, fmt.Errorf("target model %s.%s requires exactly one historical creator", target.app, target.model))
		}
		switch {
		case target == declaration.source && sourceOwnedByCreate:
			// The table and its self constraint are created by one operation.
		case r.creatorVisibleBefore(creator, declaration):
			// An earlier same-migration or explicit ancestor creator is visible.
		case creator.key == declaration.key:
			return r.declarationError(declaration, fmt.Errorf("target model %s.%s is created later in the same migration", target.app, target.model))
		case r.isAncestor(creator.key, declaration.key):
			// Explicit transitive dependency ancestry is visible.
		default:
			return r.declarationError(declaration, fmt.Errorf("target creator %s.%s is not dependency ancestry of the relation migration", creator.key.App, creator.key.Name))
		}
	}
	if r.hasModelDeletions {
		for _, key := range r.planner.graph.nodes {
			for index, op := range r.definitions[key].Operations {
				if err := r.validateLifetimeReferences(key, index, op); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (r loadedStateReconstructor) creatorVisibleBefore(creator loadedModelEvent, declaration loadedRelationDeclaration) bool {
	if creator.key == declaration.key {
		return creator.operationIndex < declaration.operationIndex
	}
	return r.isAncestor(creator.key, declaration.key)
}

func (r loadedStateReconstructor) declarationError(declaration loadedRelationDeclaration, cause error) error {
	return invalidLoadedState(r.definitions[declaration.key], declaration.operationIndex, declaration.operationKind, cause)
}

func (r loadedStateReconstructor) isAncestor(ancestor, node MigrationKey) bool {
	if ancestor == node {
		return false
	}
	ancestorPosition, ancestorExists := r.ancestors.positions[ancestor]
	nodePosition, nodeExists := r.ancestors.positions[node]
	if !ancestorExists || !nodeExists || nodePosition >= len(r.ancestors.sets) {
		return false
	}
	word := ancestorPosition / 64
	bit := uint(ancestorPosition % 64)
	return word < len(r.ancestors.sets[nodePosition]) && r.ancestors.sets[nodePosition][word]&(uint64(1)<<bit) != 0
}

func newLoadedAncestorIndex(graph *plannerGraph) loadedAncestorIndex {
	positions := make(map[MigrationKey]int, len(graph.nodes))
	for index, key := range graph.nodes {
		positions[key] = index
	}
	// Every topological order produces the same ancestor sets. Sorted graph
	// inputs make this queue deterministic without re-scanning all nodes or
	// imposing the planner's externally observable minimum-ready ordering.
	indegree := make([]int, len(graph.nodes))
	ordered := make([]int, 0, len(graph.nodes))
	for position, key := range graph.nodes {
		indegree[position] = len(graph.parents[key])
		if indegree[position] == 0 {
			ordered = append(ordered, position)
		}
	}
	for head := 0; head < len(ordered); head++ {
		for _, child := range graph.children[graph.nodes[ordered[head]]] {
			position := positions[child]
			indegree[position]--
			if indegree[position] == 0 {
				ordered = append(ordered, position)
			}
		}
	}
	if len(ordered) != len(graph.nodes) {
		// NewPlanner rejects cycles before this boundary. Preserve a closed
		// index if that invariant ever changes.
		return loadedAncestorIndex{positions: positions, sets: make([][]uint64, len(graph.nodes))}
	}
	words := (len(graph.nodes) + 63) / 64
	sets := make([][]uint64, len(graph.nodes))
	storage := make([]uint64, len(graph.nodes)*words)
	for _, position := range ordered {
		key := graph.nodes[position]
		start, end := position*words, (position+1)*words
		ancestors := storage[start:end:end]
		for _, parent := range graph.parents[key] {
			parentPosition := positions[parent]
			ancestors[parentPosition/64] |= uint64(1) << uint(parentPosition%64)
			for word := range ancestors {
				ancestors[word] |= sets[parentPosition][word]
			}
		}
		sets[position] = ancestors
	}
	return loadedAncestorIndex{positions: positions, sets: sets}
}

func loadedIdentityLess(left, right loadedModelIdentity) bool {
	if left.app != right.app {
		return left.app < right.app
	}
	return left.model < right.model
}

func (r loadedStateReconstructor) applyLoadedMigration(
	builder *loadedStateBuilder,
	migration Migration,
	direction Direction,
) error {
	return r.applyLoadedMigrationContext(context.Background(), builder, migration, direction)
}

func (r loadedStateReconstructor) applyLoadedMigrationContext(
	ctx context.Context,
	builder *loadedStateBuilder,
	migration Migration,
	direction Direction,
) error {
	step := PlanStep{Key: migration.Key(), Direction: direction}
	if ctx == nil {
		return executionContextError(step, errors.New("context is nil"))
	}
	if err := ctx.Err(); err != nil {
		return executionContextError(step, err)
	}
	if err := r.beginLoadedMigration(builder, migration, direction); err != nil {
		return err
	}
	for _, index := range operationIndices(len(migration.Operations), direction) {
		if err := ctx.Err(); err != nil {
			return executionContextError(step, err)
		}
		if err := r.applyLoadedOperation(ctx, builder, migration, index, direction); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return executionContextError(step, err)
	}
	return nil
}

func (r loadedStateReconstructor) beginLoadedMigration(
	builder *loadedStateBuilder,
	migration Migration,
	direction Direction,
) error {
	if migration.App == "" || migration.Name == "" {
		return migrationError(CategoryState, CodeInvalidState, direction, migration, NoOperation, "", errors.New("migration identity is empty"))
	}
	return nil
}

func (r loadedStateReconstructor) applyLoadedOperation(
	ctx context.Context,
	builder *loadedStateBuilder,
	migration Migration,
	index int,
	direction Direction,
) error {
	if index < 0 || index >= len(migration.Operations) {
		return migrationError(CategoryState, CodeInvalidState, direction, migration, index, "", errors.New("operation index is outside the migration"))
	}
	operation := migration.Operations[index]
	if isNilOperation(operation) {
		return migrationError(CategoryState, CodeInvalidState, direction, migration, index, "", errors.New("operation is nil"))
	}
	if operation.App() != migration.App {
		return migrationError(CategoryState, CodeInvalidState, direction, migration, index, operation.Kind(), fmt.Errorf("operation app %q does not match migration app %q", operation.App(), migration.App))
	}
	hadMany := builder.manyCount != 0
	var err error
	switch value := operation.(type) {
	case SeparateDatabaseAndState:
		state := migration
		state.Operations = value.StateOperations
		if err := r.applyLoadedMigrationContext(ctx, builder, state, direction); err != nil {
			return separatedOperationError(PlanStep{Key: migration.Key(), Direction: direction}, migration, index, value, err)
		}
	case RunData:
		_, err = value.Normalized()
	case RunSQL:
		err = value.Validate()
	case AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany:
		err = builder.changeMany(operation, direction == DirectionBackward)
	case CreateModel:
		if direction == DirectionForward {
			err = builder.createModel(value, "")
		} else {
			err = builder.deleteModel(value, "")
		}
	case RenameModel:
		err = builder.renameModel(value, direction == DirectionBackward)
	case DeleteModel:
		model := CreateModel{AppLabel: value.AppLabel, Model: value.Model}
		if direction == DirectionForward {
			err = builder.deleteModel(model, value.BeforeModel)
		} else {
			err = builder.createModel(model, value.BeforeModel)
		}
	case AddField:
		if direction == DirectionForward {
			err = builder.addField(value)
		} else {
			err = builder.removeField(value)
		}
	case RemoveField:
		var inverse AddField
		inverse, err = value.inverse()
		if err == nil {
			if direction == DirectionForward {
				err = builder.removeField(inverse)
			} else {
				err = builder.addField(inverse)
			}
		}
	case AddConstraint:
		err = builder.changeConstraint(value.AppLabel, value.ModelName, value.Constraint, direction == DirectionForward)
	case RemoveConstraint:
		err = builder.changeConstraint(value.AppLabel, value.ModelName, value.Constraint, direction == DirectionBackward)
	case RenameField:
		err = builder.renameField(value, direction == DirectionBackward)
	case AlterField:
		err = builder.alterField(value, direction == DirectionBackward)
	default:
		err = fmt.Errorf("operation type %T is not supported by state reconstruction", operation)
	}
	if err == nil && (hadMany || builder.manyCount != 0 || isManyOperation(operation)) {
		err = builder.validateMany()
	}
	if err != nil {
		return migrationError(CategoryState, CodeInvalidState, direction, migration, index, operation.Kind(), err)
	}
	return nil
}

func (builder *loadedStateBuilder) createModel(operation CreateModel, before string) error {
	normalized, err := normalizedSingleModel(operation.AppLabel, operation.Model)
	if err != nil {
		return fmt.Errorf("normalize model: %w", err)
	}
	app, exists := builder.apps[operation.AppLabel]
	if !exists {
		app = &loadedStateApp{
			models:   make(map[string]*loadedStateModel),
			goNames:  make(map[string]string),
			dbTables: make(map[string]string),
		}
		builder.apps[operation.AppLabel] = app
	}
	if _, exists := app.models[normalized.Name]; exists {
		return fmt.Errorf("model %s.%s already exists", operation.AppLabel, normalized.Name)
	}
	if other, exists := app.goNames[normalized.GoName]; exists {
		return fmt.Errorf("model %s.%s Go name collides with %s", operation.AppLabel, normalized.Name, other)
	}
	if other, exists := app.dbTables[normalized.DBTable]; exists {
		return fmt.Errorf("model %s.%s table collides with %s", operation.AppLabel, normalized.Name, other)
	}
	primaryKey, err := exactAutoPrimaryKey(normalized)
	if err != nil {
		return err
	}
	position, err := modelInsertionPosition(app.order, before)
	if err != nil {
		return err
	}
	model := newLoadedStateModel(normalized, primaryKey)
	app.models[normalized.Name] = model
	builder.manyCount += uint64(len(normalized.ManyToMany))
	app.order = slices.Insert(app.order, position, normalized.Name)
	app.goNames[normalized.GoName] = normalized.Name
	app.dbTables[normalized.DBTable] = normalized.Name
	identity := loadedModelIdentity{app: operation.AppLabel, model: normalized.Name}
	if reverse := builder.reverse[identity]; len(reverse) != 0 {
		return fmt.Errorf("model %s.%s is created after a relation reverse owner", identity.app, identity.model)
	}
	for _, field := range normalized.Fields {
		if err := builder.addRelation(identity, field); err != nil {
			return err
		}
	}
	return nil
}

func (builder *loadedStateBuilder) deleteModel(operation CreateModel, before string) error {
	want, err := normalizedSingleModel(operation.AppLabel, operation.Model)
	if err != nil {
		return fmt.Errorf("normalize model: %w", err)
	}
	app, exists := builder.apps[operation.AppLabel]
	if !exists {
		return fmt.Errorf("model %s.%s does not exist", operation.AppLabel, want.Name)
	}
	actual, exists := app.models[want.Name]
	if !exists {
		return fmt.Errorf("model %s.%s does not exist", operation.AppLabel, want.Name)
	}
	if !modelEqual(actual.value, want) {
		return fmt.Errorf("model %s.%s does not match its historical declaration", operation.AppLabel, want.Name)
	}
	identity := loadedModelIdentity{app: operation.AppLabel, model: want.Name}
	for owner := range builder.incoming[identity] {
		if owner.source != identity {
			return fmt.Errorf("model %s.%s is still targeted by relation reverse owners", identity.app, identity.model)
		}
	}
	position, err := modelRemovalPosition(app.order, want.Name, before)
	if err != nil {
		return err
	}
	for _, field := range actual.value.Fields {
		if err := builder.removeRelation(identity, field); err != nil {
			return err
		}
	}
	app.order = slices.Delete(app.order, position, position+1)
	builder.manyCount -= uint64(len(actual.value.ManyToMany))
	delete(app.models, want.Name)
	delete(app.goNames, want.GoName)
	delete(app.dbTables, want.DBTable)
	if len(app.order) == 0 {
		delete(builder.apps, operation.AppLabel)
	}
	return nil
}

func newLoadedStateModel(value ir.Model, primaryKey ir.Field) *loadedStateModel {
	model := &loadedStateModel{
		value:      value.Clone(),
		primaryKey: primaryKey.Clone(),
		fieldNames: make(map[string]int, len(value.Fields)),
		goNames:    make(map[string]string, len(value.Fields)),
		columns:    make(map[string]string, len(value.Fields)),
	}
	for index, field := range model.value.Fields {
		model.fieldNames[field.Name] = index
		model.goNames[field.GoName] = field.Name
		model.columns[field.Column] = field.Name
	}
	return model
}

func (builder *loadedStateBuilder) addField(operation AddField) error {
	identity := loadedModelIdentity{app: operation.AppLabel, model: operation.ModelName}
	model, exists := builder.model(identity)
	if !exists {
		return fmt.Errorf("model %s.%s does not exist", identity.app, identity.model)
	}
	field, err := normalizeLoadedAddedField(operation.AppLabel, operation.Field)
	if err != nil {
		return fmt.Errorf("normalize added field: %w", err)
	}
	if _, exists := model.fieldNames[field.Name]; exists {
		return fmt.Errorf("field %s.%s.%s already exists", identity.app, identity.model, field.Name)
	}
	if other, exists := model.goNames[field.GoName]; exists {
		return fmt.Errorf("field %s.%s.%s Go name collides with %s", identity.app, identity.model, field.Name, other)
	}
	if other, exists := model.columns[field.Column]; exists {
		return fmt.Errorf("field %s.%s.%s column collides with %s", identity.app, identity.model, field.Name, other)
	}
	if reverse := builder.reverse[identity]; reverse != nil {
		if owner, exists := reverse[field.Name]; exists {
			return fmt.Errorf("field %s.%s.%s collides with reverse relation %s.%s.%s", identity.app, identity.model, field.Name, owner.source.app, owner.source.model, owner.field)
		}
	}
	position, err := addedFieldPosition(model.value.Fields, operation.BeforeField)
	if err != nil {
		return err
	}
	if field.Kind == ir.FieldImage {
		candidate := model.value
		candidate.Fields = append(slices.Clone(candidate.Fields), field)
		if _, err := ir.ImageDimensionOwners(candidate); err != nil {
			return err
		}
	}
	model.goNames[field.GoName] = field.Name
	model.columns[field.Column] = field.Name
	fields := model.value.Fields
	// Step materialization borrows the previous slice as immutable Before
	// authority. Appending cannot change its elements; inserting can.
	if position < len(fields) {
		fields = slices.Clone(fields)
	}
	model.value.Fields = slices.Insert(fields, position, field.Clone())
	for index := position; index < len(model.value.Fields); index++ {
		model.fieldNames[model.value.Fields[index].Name] = index
	}
	return builder.addRelation(identity, field)
}

func (builder *loadedStateBuilder) removeField(operation AddField) error {
	identity := loadedModelIdentity{app: operation.AppLabel, model: operation.ModelName}
	model, exists := builder.model(identity)
	if !exists {
		return fmt.Errorf("model %s.%s does not exist", identity.app, identity.model)
	}
	want, err := normalizeLoadedAddedField(operation.AppLabel, operation.Field)
	if err != nil {
		return fmt.Errorf("normalize removed field: %w", err)
	}
	index, exists := model.fieldNames[want.Name]
	if !exists {
		return fmt.Errorf("field %s.%s.%s does not exist", identity.app, identity.model, want.Name)
	}
	actual := model.value.Fields[index]
	if !fieldEqual(actual, want) {
		return fmt.Errorf("field %s.%s.%s does not match AddField state", identity.app, identity.model, want.Name)
	}
	if err := validateAddedFieldPosition(model.value.Fields, index, operation.BeforeField); err != nil {
		return err
	}
	for _, constraint := range model.value.UniqueConstraints {
		if slices.Contains(constraint.Fields, actual.Name) {
			return fmt.Errorf("field %s.%s.%s is still owned by constraint %s", identity.app, identity.model, actual.Name, constraint.Name)
		}
	}
	for _, field := range model.value.Fields {
		if field.WidthField == actual.Name || field.HeightField == actual.Name {
			return fmt.Errorf("field %s.%s.%s is still owned by image %s", identity.app, identity.model, actual.Name, field.Name)
		}
	}
	if err := builder.removeRelation(identity, actual); err != nil {
		return err
	}
	// Do not shift or clear the borrowed Before snapshot's backing array.
	fields := model.value.Fields
	model.value.Fields = append(fields[:index:index], fields[index+1:]...)
	for current := index; current < len(model.value.Fields); current++ {
		model.fieldNames[model.value.Fields[current].Name] = current
	}
	delete(model.fieldNames, actual.Name)
	delete(model.goNames, actual.GoName)
	delete(model.columns, actual.Column)
	return nil
}

func normalizeLoadedAddedField(appLabel string, value ir.Field) (ir.Field, error) {
	if !identifiers.SQL(appLabel) || value.PrimaryKey || value.Kind == ir.FieldAuto {
		return ir.Field{}, fmt.Errorf("added field requires a valid app and a non-primary field")
	}
	return ir.NormalizeField(value)
}

func (builder *loadedStateBuilder) addRelation(source loadedModelIdentity, field ir.Field) error {
	if !fieldContainsRelation(field) {
		return nil
	}
	if field.Relation == nil {
		return fmt.Errorf("relation field %s.%s.%s has no relation metadata", source.app, source.model, field.Name)
	}
	target := loadedModelIdentity{app: field.Relation.Target.AppLabel, model: field.Relation.Target.ModelName}
	targetValue, exists := builder.storageModel(target)
	if !exists {
		return fmt.Errorf("historical target model %s.%s is not visible", target.app, target.model)
	}
	targetKey, keyErr := exactAutoPrimaryKeyView(targetValue)
	if keyErr != nil || targetKey.Kind != ir.FieldAuto || !targetKey.PrimaryKey || targetKey.Nullable {
		return fmt.Errorf("historical target model %s.%s requires exactly one non-null AutoField primary key", target.app, target.model)
	}
	name := field.Relation.Reverse.Name
	if name != "" {
		if _, exists := loadedModelFieldView(targetValue, name); exists {
			return fmt.Errorf("reverse relation %s.%s.%s collides with a target field", target.app, target.model, name)
		}
		owners := builder.reverse[target]
		if owners == nil {
			owners = make(map[string]loadedReverseOwner)
			builder.reverse[target] = owners
		}
		if owner, exists := owners[name]; exists {
			return fmt.Errorf("reverse relation %s.%s.%s collides with %s.%s.%s", target.app, target.model, name, owner.source.app, owner.source.model, owner.field)
		}
		owners[name] = loadedReverseOwner{source: source, field: field.Name}
	}
	owners := builder.incoming[target]
	if owners == nil {
		owners = make(map[loadedReverseOwner]struct{})
		builder.incoming[target] = owners
	}
	owner := loadedReverseOwner{source: source, field: field.Name}
	if _, duplicate := owners[owner]; duplicate {
		return fmt.Errorf("relation field %s.%s.%s has a duplicate incoming owner", source.app, source.model, field.Name)
	}
	owners[owner] = struct{}{}
	builder.relationCount++
	return nil
}

func (builder *loadedStateBuilder) removeRelation(source loadedModelIdentity, field ir.Field) error {
	if !fieldContainsRelation(field) {
		return nil
	}
	if field.Relation == nil || builder.relationCount == 0 {
		return fmt.Errorf("relation field %s.%s.%s has inconsistent loaded state", source.app, source.model, field.Name)
	}
	target := loadedModelIdentity{app: field.Relation.Target.AppLabel, model: field.Relation.Target.ModelName}
	name := field.Relation.Reverse.Name
	if name != "" {
		owners := builder.reverse[target]
		owner, exists := owners[name]
		if !exists || owner.source != source || owner.field != field.Name {
			return fmt.Errorf("reverse relation %s.%s.%s has inconsistent loaded owner", target.app, target.model, name)
		}
		delete(owners, name)
		if len(owners) == 0 {
			delete(builder.reverse, target)
		}
	}
	owners := builder.incoming[target]
	owner := loadedReverseOwner{source: source, field: field.Name}
	if _, exists := owners[owner]; !exists {
		return fmt.Errorf("relation field %s.%s.%s has an inconsistent incoming owner", source.app, source.model, field.Name)
	}
	delete(owners, owner)
	if len(owners) == 0 {
		delete(builder.incoming, target)
	}
	builder.relationCount--
	return nil
}

func (r loadedStateReconstructor) validateReadiness(ctx context.Context, steps []PlanStep) error {
	builder := newLoadedStateBuilder()
	for _, step := range steps {
		if err := r.applyLoadedMigrationContext(ctx, builder, r.definitions[step.Key], DirectionForward); err != nil {
			return err
		}
	}
	if _, err := builder.projectState(); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	for index := len(steps) - 1; index >= 0; index-- {
		if err := r.applyLoadedMigrationContext(ctx, builder, r.definitions[steps[index].Key], DirectionBackward); err != nil {
			return err
		}
	}
	if !builder.empty() {
		return invalidLoadedState(Migration{}, NoOperation, "", errors.New("full reverse readiness did not reconstruct the empty state"))
	}
	return nil
}

func (r loadedStateReconstructor) Reconstruct(request StateRequest) (ProjectState, error) {
	targets, applied, err := validateStateRequest(request)
	if err != nil {
		return EmptyProjectState(), err
	}
	var steps []PlanStep
	switch request.kind {
	case stateRequestEmpty:
		return EmptyProjectState(), nil
	case stateRequestLatest:
		steps, err = r.fullForwardProjection()
	case stateRequestBefore, stateRequestAfter:
		steps, err = r.targetProjection(targets)
		if err == nil && request.kind == stateRequestBefore {
			steps = withoutExplicitTargets(steps, targets)
		}
	case stateRequestApplied:
		if err = r.planner.CheckHistory(applied); err == nil {
			steps, err = r.fullForwardProjection()
		}
		if err == nil {
			steps = onlyAppliedSteps(steps, applied)
		}
	}
	if err != nil {
		return EmptyProjectState(), err
	}
	return r.replay(steps)
}

func (r loadedStateReconstructor) fullForwardProjection() ([]PlanStep, error) {
	return historicalFullForwardProjection(r.planner)
}

func historicalFullForwardProjection(planner Planner) ([]PlanStep, error) {
	graph := planner.graph
	if graph == nil {
		graph = emptyPlannerGraph()
	}
	steps, err := historicalTargetProjection(planner, graph.appLeaves())
	if err != nil {
		return nil, err
	}
	if len(steps) != len(graph.nodes) {
		return nil, invalidLoadedState(Migration{}, NoOperation, "", fmt.Errorf(
			"full historical projection covers %d of %d graph nodes",
			len(steps), len(graph.nodes),
		))
	}
	seen := make(map[MigrationKey]struct{}, len(steps))
	for _, step := range steps {
		if step.Direction != DirectionForward {
			return nil, invalidLoadedState(
				Migration{App: step.Key.App, Name: step.Key.Name},
				NoOperation,
				"",
				errors.New("full historical projection contains a non-forward step"),
			)
		}
		if _, exists := seen[step.Key]; exists {
			return nil, invalidLoadedState(
				Migration{App: step.Key.App, Name: step.Key.Name},
				NoOperation,
				"",
				errors.New("full historical projection repeats a graph node"),
			)
		}
		seen[step.Key] = struct{}{}
	}
	for _, key := range graph.nodes {
		if _, exists := seen[key]; !exists {
			return nil, invalidLoadedState(
				Migration{App: key.App, Name: key.Name},
				NoOperation,
				"",
				errors.New("full historical projection omits a graph node"),
			)
		}
	}
	return steps, nil
}

func (r loadedStateReconstructor) targetProjection(targets []MigrationKey) ([]PlanStep, error) {
	return historicalTargetProjection(r.planner, targets)
}

func (r loadedStateReconstructor) replay(steps []PlanStep) (ProjectState, error) {
	builder := newLoadedStateBuilder()
	for _, step := range steps {
		migration, exists := r.definitions[step.Key]
		if !exists {
			return EmptyProjectState(), invalidLoadedState(Migration{App: step.Key.App, Name: step.Key.Name}, NoOperation, "", errors.New("historical projection has no migration definition"))
		}
		if err := r.applyLoadedMigration(builder, migration, DirectionForward); err != nil {
			return EmptyProjectState(), err
		}
	}
	state, err := builder.projectState()
	if err != nil {
		return EmptyProjectState(), invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	return state, nil
}

func (r loadedStateReconstructor) builderForApplied(
	ctx context.Context,
	planner Planner,
	applied AppliedState,
) (*loadedStateBuilder, error) {
	steps, err := historicalFullForwardProjection(planner)
	if err != nil {
		return nil, err
	}
	builder := newLoadedStateBuilder()
	for _, step := range steps {
		if _, exists := applied.keys[step.Key]; !exists {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		migration, exists := r.definitions[step.Key]
		if !exists {
			return nil, invalidLoadedState(
				Migration{App: step.Key.App, Name: step.Key.Name},
				NoOperation,
				"",
				errors.New("applied historical projection has no migration definition"),
			)
		}
		if err := r.applyLoadedMigration(builder, migration, DirectionForward); err != nil {
			return nil, err
		}
	}
	return builder, nil
}

func (r loadedStateReconstructor) dryLoadedPlan(
	ctx context.Context,
	builder *loadedStateBuilder,
	plan []PlanStep,
) ([]loadedPlanStep, error) {
	seen := make(map[MigrationKey]struct{}, len(plan))
	var direction Direction
	prepared := make([]loadedPlanStep, 0, len(plan))
	for index, step := range plan {
		if !validMigrationKey(step.Key) ||
			(step.Direction != DirectionForward && step.Direction != DirectionBackward) {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("actual plan[%d] has an invalid key or direction", index),
			)
		}
		if _, exists := seen[step.Key]; exists {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("actual plan[%d] duplicates migration %s.%s", index, step.Key.App, step.Key.Name),
			)
		}
		seen[step.Key] = struct{}{}
		if _, exists := r.definitions[step.Key]; !exists {
			return nil, executionPlanError(
				CodeInvalidExecutionPlan,
				step,
				fmt.Errorf("actual plan[%d] has no sealed definition", index),
			)
		}
		if direction == "" {
			direction = step.Direction
		} else if direction != step.Direction {
			return nil, executionPlanError(
				CodeMixedDirections,
				step,
				fmt.Errorf("actual plan[%d] direction %q differs from plan direction %q", index, step.Direction, direction),
			)
		}
		if err := ctx.Err(); err != nil {
			return nil, executionContextError(step, err)
		}
		materialized, err := r.materializeLoadedStep(ctx, builder, step, false)
		if err != nil {
			return nil, err
		}
		prepared = append(prepared, loadedPlanStep{
			step:         step,
			requirements: materialized.requirements,
			seal:         materialized.seal,
		})
	}
	return prepared, nil
}

func (r loadedStateReconstructor) materializeLoadedStep(
	ctx context.Context,
	builder *loadedStateBuilder,
	step PlanStep,
	includeExecutionState bool,
) (loadedMaterializedStep, error) {
	migration, exists := r.definitions[step.Key]
	if !exists {
		return loadedMaterializedStep{}, executionPlanError(
			CodeInvalidExecutionPlan,
			step,
			errors.New("actual plan step has no sealed definition"),
		)
	}
	indices := operationIndices(len(migration.Operations), step.Direction)
	if len(indices) > loadedDerivedIntentMaxOperations {
		return loadedMaterializedStep{}, migrationError(
			CategoryState, CodeInvalidState, step.Direction, migration,
			NoOperation, "", fmt.Errorf(
				"derived relation intent has %d operations, maximum %d",
				len(indices), loadedDerivedIntentMaxOperations,
			),
		)
	}
	budget := &loadedDerivedIntentBudget{Budget: irresource.New(irresource.Limits{
		Fields: loadedDerivedIntentMaxFields, StringBytes: loadedDerivedIntentMaxStringBytes,
		Nodes: loadedDerivedIntentMaxNodes, Bytes: loadedDerivedIntentMaxAggregateBytes,
	})}
	if err := budget.ConsumeNodes("transition", 1); err != nil {
		return loadedMaterializedStep{}, loadedDerivedIntentError(step, migration, NoOperation, "", err)
	}
	if err := budget.ConsumeString("transition.migration.app", step.Key.App); err != nil {
		return loadedMaterializedStep{}, loadedDerivedIntentError(step, migration, NoOperation, "", err)
	}
	if err := budget.ConsumeString("transition.migration.name", step.Key.Name); err != nil {
		return loadedMaterializedStep{}, loadedDerivedIntentError(step, migration, NoOperation, "", err)
	}
	if err := budget.ConsumeNodes("operations", len(indices)); err != nil {
		return loadedMaterializedStep{}, loadedDerivedIntentError(step, migration, NoOperation, "", err)
	}

	beforeFormat := StateFormatVersion
	if err := r.beginLoadedMigration(builder, migration, step.Direction); err != nil {
		return loadedMaterializedStep{}, err
	}

	historical, err := r.dataScopeBuilder(ctx, migration, step.Direction)
	if err != nil {
		return loadedMaterializedStep{}, err
	}
	var catalog *loadedCatalogTracker
	if migration.hasSeparatedOperations() {
		catalog = &loadedCatalogTracker{app: migration.App, observed: make(map[string]ir.Model), pending: make(map[string]migrationgraph.CatalogChange)}
	}
	operationViews, requirements, err := r.materializeOperationViews(ctx, builder, historical, migration, step, budget, catalog, 0)
	if err != nil {
		return loadedMaterializedStep{}, err
	}
	var hasSeparatedSQL, hasTyped bool
	for i := range operationViews {
		_, sql := operationViews[i].operation.(RunSQL)
		hasSeparatedSQL = hasSeparatedSQL || operationViews[i].separatedSQL
		hasTyped = hasTyped || !sql
		ordinal := i
		if step.Direction == DirectionBackward {
			ordinal = len(operationViews) - i - 1
		}
		operationViews[i].intentIndex = ordinal
	}
	if hasSeparatedSQL && hasTyped {
		requirements |= loadedRequiresCatalogCheckpoints
	}
	if err := validateLoadedRelationMutationAuthorities(step, migration, operationViews); err != nil {
		return loadedMaterializedStep{}, err
	}

	intent := loadedRelationIntent{}
	if requirements&loadedRequiresCatalogCheckpoints != 0 {
		intent.finalCatalog = catalog.finalCatalog()
	}
	if len(operationViews) != 0 {
		intent.operations = make([]loadedRelationOperation, len(operationViews))
		for viewIndex := range operationViews {
			view := operationViews[viewIndex]
			requirements |= loadedManyRequirements(view.before) | loadedManyRequirements(view.after)
			if modelHasUniqueConstraints(view.before) || modelHasUniqueConstraints(view.after) {
				requirements |= loadedRequiresUniqueConstraints
			}
			if modelHasColumnIndexes(view.before) || modelHasColumnIndexes(view.after) {
				requirements |= loadedRequiresColumnIndexes
			}
			for _, related := range view.relatedModels {
				requirements |= loadedManyRequirements(related.Model)
				if modelHasUniqueConstraints(related.Model) {
					requirements |= loadedRequiresUniqueConstraints
				}
				if modelHasColumnIndexes(related.Model) {
					requirements |= loadedRequiresColumnIndexes
				}
			}
			kind, err := loadedBackendOperationKind(view.operation, step.Direction)
			if err != nil {
				return loadedMaterializedStep{}, migrationError(
					CategoryState, CodeInvalidState, step.Direction, migration,
					view.index, view.operation.Kind(), err,
				)
			}
			backendTargets := make([]loadedRelationBackendTarget, len(view.targets))
			for targetIndex := range view.targets {
				requirements |= loadedManyRequirements(view.targets[targetIndex].targetModel)
				if modelHasUniqueConstraints(view.targets[targetIndex].targetModel) {
					requirements |= loadedRequiresUniqueConstraints
				}
				if modelHasColumnIndexes(view.targets[targetIndex].targetModel) {
					requirements |= loadedRequiresColumnIndexes
				}
				backendTargets[targetIndex] = loadedRelationBackendTarget{
					sourceField: view.sourceFields[targetIndex].Clone(),
					targetModel: view.targets[targetIndex].targetModel.Clone(),
					targetKey:   view.targets[targetIndex].targetPrimaryKey.Clone(),
				}
			}
			intent.operations[viewIndex] = loadedRelationOperation{
				operationIndex: view.intentIndex,
				separatedSQL:   view.separatedSQL,
				kind:           kind,
				before:         loadedOptionalModel(view.before, view.beforeExists),
				after:          loadedOptionalModel(view.after, view.afterExists),
				targets:        backendTargets,
				relatedModels:  migrationgraph.CloneMigrationModels(view.relatedModels),
			}
			if data, ok := view.operation.(RunData); ok {
				intent.operations[viewIndex].data = &data
			}
			if sql, ok := view.operation.(RunSQL); ok {
				intent.operations[viewIndex].statements = migrationsql.Clone(sql.statements(step.Direction))
			}
		}
	}

	// Prove each declared physical history before execution. Catalog checks
	// around separated SQL use the live migration transaction.
	if !includeExecutionState && migration.hasSeparatedOperations() {
		_, err := migrationgraph.ResolveMigrationGraphPlan(step.Key.App, step.Key.Name, step.Direction == DirectionBackward, loadedBackendRelationIntent(intent))
		if err != nil {
			return loadedMaterializedStep{}, loadedRelationCapabilityError(step, migration, "separated physical operation graph: "+err.Error())
		}
	}
	stateUnchanged := includeExecutionState && len(indices) == 0
	var after ProjectState
	if includeExecutionState && !stateUnchanged {
		var err error
		after, err = builder.projectState()
		if err != nil {
			return loadedMaterializedStep{}, migrationError(
				CategoryState, CodeInvalidState, step.Direction, migration,
				NoOperation, "", err,
			)
		}
	}
	seal, err := sealLoadedStep(loadedStepSealPayload{
		Direction:    step.Direction,
		App:          step.Key.App,
		Migration:    step.Key.Name,
		BeforeFormat: beforeFormat,
		AfterFormat:  StateFormatVersion,
		Operations:   loadedRelationSealOperations(intent),
		FinalCatalog: intent.finalCatalog,
	})
	if err != nil {
		return loadedMaterializedStep{}, migrationError(
			CategoryState, CodeInvalidState, step.Direction, migration,
			NoOperation, "", fmt.Errorf("seal loaded migration step: %w", err),
		)
	}
	return loadedMaterializedStep{
		prepared: preparedPlanStep{
			step:      step,
			migration: migration,
			after:     after,
		},
		execution:      operationViews,
		intent:         intent,
		requirements:   requirements,
		stateUnchanged: stateUnchanged,
		seal:           seal,
	}, nil
}

func (r loadedStateReconstructor) materializeOperationViews(
	ctx context.Context,
	builder, historical *loadedStateBuilder,
	migration Migration,
	step PlanStep,
	budget *loadedDerivedIntentBudget,
	catalog *loadedCatalogTracker,
	start int,
) ([]loadedOperationView, loadedRelationRequirements, error) {
	indices := operationIndices(len(migration.Operations), step.Direction)
	operationViews := make([]loadedOperationView, 0, len(indices))
	var requirements loadedRelationRequirements
	for intentIndex, operationIndex := range indices {
		if err := ctx.Err(); err != nil {
			return nil, 0, executionContextError(step, err)
		}
		operation := migration.Operations[operationIndex]
		if isNilOperation(operation) {
			return nil, 0, migrationError(
				CategoryState, CodeInvalidState, step.Direction, migration,
				operationIndex, "", errors.New("operation is nil"),
			)
		}
		if separated, ok := operation.(SeparateDatabaseAndState); ok {
			position := start + len(operationViews)
			views, needed, err := r.separatedViews(ctx, builder, historical, step, migration, separated, budget, catalog, position)
			if err != nil {
				return nil, 0, separatedOperationError(step, migration, operationIndex, separated, err)
			}
			for i := range views {
				views[i].index = operationIndex
			}
			if err := catalog.finishGroup(separated, step.Direction, position, views, builder, budget); err != nil {
				return nil, 0, loadedDerivedIntentError(step, migration, operationIndex, separated.Kind(), err)
			}
			operationViews = append(operationViews, views...)
			requirements |= needed
			continue
		}
		if sql, ok := operation.(RunSQL); ok {
			if err := migrationsql.Charge(&budget.Budget, "run_sql", sql.statements(step.Direction)); err != nil {
				return nil, 0, loadedDerivedIntentError(step, migration, operationIndex, sql.Kind(), err)
			}
			operationViews = append(operationViews, loadedOperationView{index: operationIndex, operation: sql, appLabel: sql.App()})
			requirements |= loadedRequiresRunSQL
			continue
		}
		if data, ok := operation.(RunData); ok {
			models, err := dataScopeModels(ctx, historical, builder, data)
			if err != nil {
				return nil, 0, migrationError(CategoryState, CodeInvalidState, step.Direction, migration, operationIndex, data.Kind(), err)
			}
			if err := budget.scanOperation(intentIndex, ir.Model{}, ir.Model{}, nil, nil, models); err != nil {
				return nil, 0, loadedDerivedIntentError(step, migration, operationIndex, data.Kind(), err)
			}
			operationViews = append(operationViews, loadedOperationView{index: operationIndex, operation: data, appLabel: data.App(), relatedModels: migrationgraph.CloneMigrationModels(models)})
			catalog.observe(operationViews[len(operationViews)-1])
			requirements |= loadedRequiresHistoricalData
			continue
		}
		if historical != nil {
			if err := r.applyLoadedOperation(ctx, historical, migration, operationIndex, step.Direction); err != nil {
				return nil, 0, err
			}
		}
		appLabel, modelName := operationSourceModel(operation)
		afterName := modelName
		if rename, ok := operation.(RenameModel); ok {
			old, next := rename.models(step.Direction == DirectionBackward)
			modelName, afterName = old.Name, next.Name
		}
		beforeModel, beforeExists := loadedBuilderModelView(builder, loadedModelIdentity{app: appLabel, model: modelName})
		changedRelationFields := operationRelationFieldViews(operation)
		if err := r.applyLoadedOperation(ctx, builder, migration, operationIndex, step.Direction); err != nil {
			return nil, 0, err
		}
		afterModel, afterExists := loadedBuilderModelView(builder, loadedModelIdentity{app: appLabel, model: afterName})
		kind, err := loadedBackendOperationKind(operation, step.Direction)
		if err != nil {
			return nil, 0, migrationError(
				CategoryState, CodeInvalidState, step.Direction, migration,
				operationIndex, operation.Kind(), err,
			)
		}
		sourceModel := afterModel
		sourceExists := afterExists
		// The physical mutation determines the authority boundary. A forward
		// RemoveField uses Before just like a reversed AddField; its reversal
		// uses After. Direction alone cannot distinguish these operations.
		if kind == loadedRelationDeleteModel || kind == loadedRelationRemoveField ||
			isManyOperation(operation) && len(beforeModel.ManyToMany) > len(afterModel.ManyToMany) {
			sourceModel, sourceExists = beforeModel, beforeExists
		}
		targets, relatedModels, err := loadedBuilderRelationGraph(ctx, builder, migration, operationIndex, step.Direction, sourceModel)
		if err != nil {
			return nil, 0, err
		}
		if len(targets) != 0 && !sourceExists {
			return nil, 0, migrationError(
				CategoryState, CodeInvalidState, step.Direction, migration,
				operationIndex, operation.Kind(), fmt.Errorf("relation source model %s.%s is missing", appLabel, modelName),
			)
		}
		sourceFields := make([]ir.Field, len(targets))
		for targetIndex := range targets {
			sourceField, fieldExists := loadedModelFieldView(sourceModel, targets[targetIndex].sourceFieldName)
			if !fieldExists || !fieldContainsRelation(sourceField) {
				return nil, 0, migrationError(
					CategoryState, CodeInvalidState, step.Direction, migration,
					operationIndex, operation.Kind(), fmt.Errorf("relation source field %s.%s.%s is missing", appLabel, modelName, targets[targetIndex].sourceFieldName),
				)
			}
			sourceFields[targetIndex] = sourceField
		}
		if err := budget.scanOperation(
			intentIndex,
			loadedOptionalModelView(beforeModel, beforeExists),
			loadedOptionalModelView(afterModel, afterExists),
			sourceFields,
			targets,
			relatedModels,
		); err != nil {
			return nil, 0, loadedDerivedIntentError(step, migration, operationIndex, operation.Kind(), err)
		}
		// Capability bits describe the operation's mutation, not retained
		// relations that are carried only to seal the complete model boundary.
		// A scalar Add/Remove on a relation-bearing model therefore transports
		// target authority without requiring a relation Add/Remove capability.
		// UniqueConstraints additionally requires validating retained constraints
		// on the complete physical model boundary; those bits are collected below.
		if alteration, ok := operation.(AlterField); ok {
			alteration, err = alteration.normalized()
			if err != nil {
				return nil, 0, migrationError(CategoryState, CodeInvalidState, step.Direction, migration, operationIndex, operation.Kind(), err)
			}
			change, err := ir.ClassifyFieldChange(alteration.Before, alteration.After)
			if err != nil {
				return nil, 0, migrationError(CategoryState, CodeInvalidState, step.Direction, migration, operationIndex, operation.Kind(), err)
			}
			if change == ir.ChangeRelation {
				requirements |= loadedRequiresAlterFieldRelation
			}
			if change == ir.ChangeNullability {
				requirements |= loadedRequiresAlterFieldNullability
			}
			if alteration.Before.Unique != alteration.After.Unique {
				requirements |= loadedRequiresUniqueConstraints
			} else if change == ir.ChangeDecimalPrecision {
				requirements |= loadedRequiresAlterFieldDecimalPrecision
			} else if change == ir.ChangeStringSemantics || change == ir.ChangeIndex &&
				(alteration.Before.Kind != alteration.After.Kind || alteration.Before.AllowUnicode != alteration.After.AllowUnicode ||
					alteration.Before.WidthField != alteration.After.WidthField || alteration.Before.HeightField != alteration.After.HeightField) {
				requirements |= loadedRequiresAlterFieldStringSemantics
			} else if change == ir.ChangeEditable || change == ir.ChangeBinaryLength {
				requirements |= loadedRequiresAlterFieldInputPolicy
			} else if change == ir.ChangeBlank {
				requirements |= loadedRequiresAlterFieldBlank
			} else if change == ir.ChangeChoices {
				requirements |= loadedRequiresAlterFieldChoices
			}
		} else if _, ok := operation.(RenameModel); ok {
			requirements |= loadedRequiresRenameModel
		} else if _, ok := operation.(DeleteModel); ok {
			requirements |= loadedRequiresDeleteModel | loadedRequirementsForSourceFields(kind, changedRelationFields)
		} else if _, ok := operation.(RenameField); ok {
			requirements |= loadedRequiresRenameField
		} else if _, ok := operation.(AlterManyToMany); ok {
			requirements |= loadedRequiresAlterFieldBlank
		} else {
			requirements |= loadedRequirementsForSourceFields(kind, changedRelationFields)
		}
		operationViews = append(operationViews, loadedOperationView{
			index:         operationIndex,
			operation:     operation,
			appLabel:      appLabel,
			before:        beforeModel,
			beforeExists:  beforeExists,
			after:         afterModel,
			afterExists:   afterExists,
			sourceFields:  sourceFields,
			targets:       targets,
			relatedModels: relatedModels,
		})
		catalog.observe(operationViews[len(operationViews)-1])
	}
	return operationViews, requirements, nil
}

// validateLoadedRelationMutationAuthorities validates the complete relation
// graph in both the whole-plan dry pass and execution rematerialization. The
// backend repeats this check against detached, sealed intent before any I/O.
func validateLoadedRelationMutationAuthorities(
	step PlanStep,
	migration Migration,
	views []loadedOperationView,
) error {
	for _, view := range views {
		kind, err := loadedBackendOperationKind(view.operation, step.Direction)
		if err != nil {
			return loadedRelationCapabilityError(step, migration, err.Error())
		}
		targets := make([]migrationgraph.MigrationTarget, len(view.targets))
		for index, target := range view.targets {
			targets[index] = migrationgraph.MigrationTarget{
				SourceField: view.sourceFields[index], TargetModel: target.targetModel,
				TargetKey: target.targetPrimaryKey,
			}
		}
		physical := migrationgraph.MigrationOperation{
			OperationIndex: view.intentIndex, Kind: migrationgraph.MigrationOperationKind(kind),
			Before:  loadedOptionalModelView(view.before, view.beforeExists),
			After:   loadedOptionalModelView(view.after, view.afterExists),
			Targets: targets, RelatedModels: view.relatedModels,
		}
		if sql, ok := view.operation.(RunSQL); ok {
			physical.Statements = sql.statements(step.Direction)
		}
		_, err = migrationgraph.ResolveMigrationGraph(view.appLabel, physical)
		if err != nil {
			return loadedRelationCapabilityError(step, migration, err.Error())
		}
	}
	return nil
}

func loadedBuilderModelView(builder *loadedStateBuilder, identity loadedModelIdentity) (ir.Model, bool) {
	model, exists := builder.model(identity)
	if !exists {
		return ir.Model{}, false
	}
	return model.value, true
}

// loadedBuilderRelationGraph borrows an operation's exact source boundary
// and the visible historical target closure. The source override is essential
// for self creation and backward removal, where the mutable builder is already
// at the opposite side of that operation. All other vertices are unchanged by
// the single-model operation and must actually exist in the builder.
func loadedBuilderRelationGraph(
	ctx context.Context,
	builder *loadedStateBuilder,
	migration Migration,
	operationIndex int,
	direction Direction,
	source ir.Model,
) ([]loadedRelationTargetView, []migrationgraph.MigrationModel, error) {
	operation := migration.Operations[operationIndex]
	fail := func(err error) ([]loadedRelationTargetView, []migrationgraph.MigrationModel, error) {
		return nil, nil, migrationError(CategoryState, CodeInvalidState, direction, migration,
			operationIndex, operation.Kind(), err)
	}
	app, _ := operationSourceModel(operation)
	sourceIdentity := ir.ModelIdentity{AppLabel: app, ModelName: source.Name}
	direct := map[ir.ModelIdentity]bool{sourceIdentity: true}
	fields := make([]ir.Field, 0)
	for _, field := range source.Fields {
		if !fieldContainsRelation(field) {
			continue
		}
		if field.Relation == nil || field.Kind != ir.FieldForeignKey {
			return fail(fmt.Errorf("relation field %q has invalid metadata", field.Name))
		}
		fields = append(fields, field)
		direct[field.Relation.Target] = true
	}
	roots := []migrationgraph.MigrationModel{{AppLabel: app, Model: source}}
	fieldRename, renamesField := operation.(RenameField)
	_, renamesModel := operation.(RenameModel)
	if renamesModel || renamesField && fieldRename.Before.PrimaryKey {
		var err error
		roots, err = builder.renameRoots(ctx, roots, sourceIdentity, renamesModel)
		if err != nil {
			return fail(err)
		}
	}
	if len(fields) == 0 && len(source.ManyToMany) == 0 && len(roots) == 1 {
		return nil, nil, nil
	}
	models, err := historicalModelClosure(ctx, builder, roots)
	if err != nil {
		return fail(err)
	}
	targets := make([]loadedRelationTargetView, 0, len(fields))
	for _, field := range fields {
		target := models[field.Relation.Target]
		key, err := exactAutoPrimaryKeyView(target)
		if err != nil {
			return fail(err)
		}
		targets = append(targets, loadedRelationTargetView{
			sourceFieldName: field.Name, targetModel: target, targetPrimaryKey: key,
		})
	}
	related := make([]migrationgraph.MigrationModel, 0)
	for identity, model := range models {
		if !direct[identity] {
			related = append(related, migrationgraph.MigrationModel{AppLabel: identity.AppLabel, Model: model})
		}
	}
	sort.Slice(related, func(left, right int) bool {
		if related[left].AppLabel != related[right].AppLabel {
			return related[left].AppLabel < related[right].AppLabel
		}
		return related[left].Model.Name < related[right].Model.Name
	})
	return targets, related, nil
}

// historicalModelClosure resolves concrete and automatic through models once
// for all roots, with one traversal and byte budget for the operation.
func historicalModelClosure(ctx context.Context, builder *loadedStateBuilder, roots []migrationgraph.MigrationModel) (map[ir.ModelIdentity]ir.Model, error) {
	budget := irresource.New(irresource.Limits{
		Fields: loadedDerivedIntentMaxFields, StringBytes: loadedDerivedIntentMaxStringBytes,
		Nodes: loadedDerivedIntentMaxNodes, Bytes: loadedDerivedIntentMaxAggregateBytes,
	})
	scan := func(identity ir.ModelIdentity, model ir.Model) error {
		if err := budget.ConsumeString("relation_graph.app", identity.AppLabel); err != nil {
			return err
		}
		return budget.ScanModel("relation_graph.model", model)
	}
	models := make(map[ir.ModelIdentity]ir.Model, len(roots))
	queue := make([]ir.ModelIdentity, 0, len(roots))
	for _, root := range roots {
		id := root.Identity()
		if err := scan(id, root.Model); err != nil {
			return nil, err
		}
		models[id] = root.Model
		queue = append(queue, id)
	}
	for position := 0; position < len(queue); position++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		model := models[queue[position]]
		for _, field := range model.ManyToMany {
			if field.Through != nil {
				continue
			}
			derived, err := ir.AutomaticThroughModel(queue[position].AppLabel, model, field)
			if err != nil {
				return nil, err
			}
			id := field.StorageThrough(queue[position]).Model
			if previous, exists := models[id]; exists {
				if !previous.Equal(derived) {
					return nil, fmt.Errorf("automatic storage model has conflicting historical snapshots")
				}
				continue
			}
			if len(models) >= loadedDerivedIntentMaxTargets {
				return nil, fmt.Errorf("historical relation graph exceeds %d models", loadedDerivedIntentMaxTargets)
			}
			if err := scan(id, derived); err != nil {
				return nil, err
			}
			models[id] = derived
			queue = append(queue, id)
		}
		for _, identity := range migrationgraph.References(queue[position].AppLabel, model) {
			if _, exists := models[identity]; exists {
				continue
			}
			if len(models) >= loadedDerivedIntentMaxTargets {
				return nil, fmt.Errorf("historical relation graph exceeds %d models", loadedDerivedIntentMaxTargets)
			}
			target, exists := builder.storageModel(loadedModelIdentity{app: identity.AppLabel, model: identity.ModelName})
			if !exists {
				return nil, fmt.Errorf("historical target model %s.%s is not visible", identity.AppLabel, identity.ModelName)
			}
			if err := scan(identity, target); err != nil {
				return nil, err
			}
			if _, err := exactAutoPrimaryKeyView(target); err != nil {
				return nil, err
			}
			models[identity] = target
			queue = append(queue, identity)
		}
	}
	return models, nil
}

func loadedModelFieldView(model ir.Model, name string) (ir.Field, bool) {
	for index := range model.Fields {
		if model.Fields[index].Name == name {
			return model.Fields[index], true
		}
	}
	return ir.Field{}, false
}

func loadedOptionalModelView(model ir.Model, exists bool) ir.Model {
	if !exists {
		return ir.Model{}
	}
	return model
}

func loadedDerivedIntentError(
	step PlanStep,
	migration Migration,
	operationIndex int,
	operationKind string,
	err error,
) error {
	return migrationError(
		CategoryState,
		CodeInvalidState,
		step.Direction,
		migration,
		operationIndex,
		operationKind,
		fmt.Errorf("derived relation intent resource limit: %w", err),
	)
}

func (budget *loadedDerivedIntentBudget) scanOperation(
	operationIndex int,
	before ir.Model,
	after ir.Model,
	sourceFields []ir.Field,
	targets []loadedRelationTargetView,
	relatedModels []migrationgraph.MigrationModel,
) error {
	prefix := fmt.Sprintf("operations[%d]", operationIndex)
	if err := budget.ScanModel(prefix+".before", before); err != nil {
		return err
	}
	if err := budget.ScanModel(prefix+".after", after); err != nil {
		return err
	}
	if len(targets) > loadedDerivedIntentMaxTargets {
		return fmt.Errorf("%s has %d targets, maximum %d", prefix, len(targets), loadedDerivedIntentMaxTargets)
	}
	if len(sourceFields) != len(targets) {
		return fmt.Errorf("%s target source-field count is inconsistent", prefix)
	}
	if err := budget.ConsumeNodes(prefix+".targets", len(targets)); err != nil {
		return err
	}
	for targetIndex := range targets {
		targetPrefix := fmt.Sprintf("%s.targets[%d]", prefix, targetIndex)
		if err := budget.ScanField(targetPrefix+".source_field", sourceFields[targetIndex]); err != nil {
			return err
		}
		if err := budget.ScanModel(targetPrefix+".target_model", targets[targetIndex].targetModel); err != nil {
			return err
		}
		if err := budget.ScanField(targetPrefix+".target_key", targets[targetIndex].targetPrimaryKey); err != nil {
			return err
		}
	}
	if err := budget.ConsumeNodes(prefix+".related_models", len(relatedModels)); err != nil {
		return err
	}
	for index, model := range relatedModels {
		path := fmt.Sprintf("%s.related_models[%d]", prefix, index)
		if err := budget.ConsumeString(path+".app", model.AppLabel); err != nil {
			return err
		}
		if err := budget.ScanModel(path+".model", model.Model); err != nil {
			return err
		}
	}
	return nil
}

func loadedBackendOperationKind(operation Operation, direction Direction) (loadedRelationOperationKind, error) {
	switch operation.(type) {
	case RunSQL:
		return loadedRunSQL, nil
	case RunData:
		return loadedRunData, nil
	case AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany:
		return loadedRelationAlterManyToMany, nil
	case CreateModel:
		if direction == DirectionForward {
			return loadedRelationCreateModel, nil
		}
		return loadedRelationDeleteModel, nil
	case RenameModel:
		return loadedRenameModel, nil
	case DeleteModel:
		if direction == DirectionForward {
			return loadedRelationDeleteModel, nil
		}
		return loadedRelationCreateModel, nil
	case AddField:
		if direction == DirectionForward {
			return loadedRelationAddField, nil
		}
		return loadedRelationRemoveField, nil
	case RemoveField:
		if direction == DirectionForward {
			return loadedRelationRemoveField, nil
		}
		return loadedRelationAddField, nil
	case AddConstraint:
		if direction == DirectionForward {
			return loadedRelationAddConstraint, nil
		}
		return loadedRelationRemoveConstraint, nil
	case RemoveConstraint:
		if direction == DirectionForward {
			return loadedRelationRemoveConstraint, nil
		}
		return loadedRelationAddConstraint, nil
	case RenameField:
		return loadedRenameField, nil
	case AlterField:
		return loadedRelationAlterField, nil
	default:
		return 0, fmt.Errorf("operation type %T is not supported by the loaded relation lifecycle", operation)
	}
}

func loadedRequirementsForSourceFields(
	kind loadedRelationOperationKind,
	fields []ir.Field,
) loadedRelationRequirements {
	if len(fields) == 0 {
		return 0
	}
	switch kind {
	case loadedRelationCreateModel, loadedRelationDeleteModel:
		return loadedRequiresCreateModelForeignKeys
	case loadedRelationAddField:
		if fields[0].Nullable {
			return loadedRequiresAddNullableForeignKey
		}
		return loadedRequiresAddRequiredForeignKeyToEmptyTable
	case loadedRelationRemoveField:
		return loadedRequiresRemoveForeignKey
	default:
		return 0
	}
}

func loadedOptionalModel(model ir.Model, exists bool) ir.Model {
	if !exists {
		return ir.Model{}
	}
	return model.Clone()
}

func loadedSparseProjectState(app string, model ir.Model, exists bool) ProjectState {
	state := EmptyProjectState()
	if !exists {
		return state
	}
	state.apps[app] = ir.Schema{
		FormatVersion: ir.CurrentFormatVersion,
		AppLabel:      app,
		Models:        []ir.Model{model.Clone()},
	}
	return state
}

func loadedRelationSealOperations(intent loadedRelationIntent) []loadedRelationOperationSeal {
	operations := make([]loadedRelationOperationSeal, len(intent.operations))
	for operationIndex := range intent.operations {
		operation := intent.operations[operationIndex]
		targets := make([]loadedRelationTargetSeal, len(operation.targets))
		for targetIndex := range operation.targets {
			target := operation.targets[targetIndex]
			targets[targetIndex] = loadedRelationTargetSeal{
				SourceField: target.sourceField.Clone(),
				TargetModel: target.targetModel.Clone(),
				TargetKey:   target.targetKey.Clone(),
			}
		}
		operations[operationIndex] = loadedRelationOperationSeal{
			Data:           operation.data,
			Statements:     operation.statements,
			SeparatedSQL:   operation.separatedSQL,
			OperationIndex: operation.operationIndex,
			Kind:           operation.kind,
			Before:         operation.before.Clone(),
			After:          operation.after.Clone(),
			Targets:        targets,
			RelatedModels:  migrationgraph.CloneMigrationModels(operation.relatedModels),
		}
	}
	return operations
}

func sealLoadedStep(payload loadedStepSealPayload) ([sha256.Size]byte, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(encoded), nil
}

func operationSourceModel(operation Operation) (string, string) {
	switch value := operation.(type) {
	case AddManyToMany:
		return value.AppLabel, value.ModelName
	case RemoveManyToMany:
		return value.AppLabel, value.ModelName
	case RenameManyToMany:
		return value.AppLabel, value.ModelName
	case AlterManyToMany:
		return value.AppLabel, value.ModelName
	case RenameModel:
		return value.AppLabel, value.Before.Name
	case DeleteModel:
		return value.AppLabel, value.Model.Name
	case CreateModel:
		return value.AppLabel, value.Model.Name
	case AddField:
		return value.AppLabel, value.ModelName
	case RemoveField:
		return value.AppLabel, value.ModelName
	case AddConstraint:
		return value.AppLabel, value.ModelName
	case RemoveConstraint:
		return value.AppLabel, value.ModelName
	case RenameField:
		return value.AppLabel, value.ModelName
	case AlterField:
		return value.AppLabel, value.ModelName
	default:
		return operation.App(), ""
	}
}

func operationRelationFieldViews(operation Operation) []ir.Field {
	fields := make([]ir.Field, 0)
	appendRelations := func(values []ir.Field) {
		for index := range values {
			if fieldContainsRelation(values[index]) {
				fields = append(fields, values[index])
			}
		}
	}
	switch value := operation.(type) {
	case DeleteModel:
		appendRelations(value.Model.Fields)
	case CreateModel:
		appendRelations(value.Model.Fields)
	case AddField:
		if fieldContainsRelation(value.Field) {
			fields = append(fields, value.Field)
		}
	case RemoveField:
		if fieldContainsRelation(value.Field) {
			fields = append(fields, value.Field)
		}
	}
	return fields
}

func exactAutoPrimaryKey(model ir.Model) (ir.Field, error) {
	key, err := exactAutoPrimaryKeyView(model)
	if err != nil {
		return ir.Field{}, err
	}
	return key.Clone(), nil
}

func exactAutoPrimaryKeyView(model ir.Model) (ir.Field, error) {
	var key ir.Field
	count := 0
	for index := range model.Fields {
		if model.Fields[index].PrimaryKey {
			key = model.Fields[index]
			count++
		}
	}
	if count != 1 {
		return ir.Field{}, fmt.Errorf("historical target model %s requires exactly one primary key", model.Name)
	}
	if key.Kind != ir.FieldAuto || key.Nullable {
		return ir.Field{}, fmt.Errorf("historical target model %s primary key must be a non-nullable AutoField", model.Name)
	}
	return key, nil
}

func operationKindAt(migration Migration, index int) string {
	if index < 0 || index >= len(migration.Operations) || isNilOperation(migration.Operations[index]) {
		return ""
	}
	return migration.Operations[index].Kind()
}

func invalidLoadedState(migration Migration, operationIndex int, operation string, cause error) error {
	return migrationError(CategoryState, CodeInvalidState, DirectionForward, migration, operationIndex, operation, cause)
}

type loadedResourceViolation struct {
	migration     Migration
	operation     int
	operationKind string
	path          string
	reason        string
}

type loadedResourceScanCounts struct {
	definitions uint64
	operations  uint64
	fields      uint64
}

type loadedResourceBudget struct {
	nodes        uint64
	bytes        uint64
	nodeOverflow bool
	byteOverflow bool
	best         *loadedResourceViolation
	scan         loadedResourceScanCounts
}

// validateLoadedDefinitionResources is deliberately the first operation over
// caller-owned definition contents at the loader-authorized boundary. It does
// not sort, clone, normalize, or canonicalize any slice or nested IR value.
func validateLoadedDefinitionResources(definitions []Migration) error {
	_, err := scanLoadedDefinitionResources(definitions)
	return err
}

func scanLoadedDefinitionResources(definitions []Migration) (loadedResourceScanCounts, error) {
	if len(definitions) > maxLoadedDefinitions {
		return loadedResourceScanCounts{}, invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded definition count exceeds resource limit"))
	}
	budget := loadedResourceBudget{}
	loadedConsumeNodes(&budget, uint64(len(definitions)))
	for definitionIndex := range definitions {
		if budget.nodeOverflow {
			break
		}
		budget.scan.definitions++
		definition := definitions[definitionIndex]
		definitionStart := budget.bytes
		loadedConsumeString(&budget, definition, NoOperation, "", "app", definition.App, false)
		loadedConsumeString(&budget, definition, NoOperation, "", "name", definition.Name, false)
		if len(definition.Dependencies) > maxLoadedDependencies {
			loadedConsiderViolation(&budget, loadedResourceViolation{migration: definition, operation: NoOperation, path: "dependencies", reason: "dependency_count"})
		} else {
			loadedConsumeNodes(&budget, uint64(len(definition.Dependencies)))
			if budget.nodeOverflow {
				break
			}
			for index := range definition.Dependencies {
				loadedConsumeString(&budget, definition, NoOperation, "", fmt.Sprintf("dependencies[%d].app", index), definition.Dependencies[index].App, false)
				loadedConsumeString(&budget, definition, NoOperation, "", fmt.Sprintf("dependencies[%d].name", index), definition.Dependencies[index].Name, false)
			}
		}
		if len(definition.Operations) > maxLoadedOperations {
			loadedConsiderViolation(&budget, loadedResourceViolation{migration: definition, operation: NoOperation, path: "operations", reason: "operation_count"})
		} else {
			loadedConsumeNodes(&budget, uint64(len(definition.Operations)))
			if budget.nodeOverflow {
				break
			}
			remainingOperations := maxLoadedOperations - len(definition.Operations)
			for operationIndex, operation := range definition.Operations {
				if budget.nodeOverflow {
					break
				}
				if separated, ok := operationValue(operation).(SeparateDatabaseAndState); ok {
					if err := separated.checkChildren(0, &remainingOperations); err != nil {
						return budget.scan, invalidLoadedState(definition, operationIndex, separated.Kind(), err)
					}
				}
				loadedScanOperationResource(&budget, definition, operationIndex, operation)
			}
		}
		if !budget.byteOverflow && budget.bytes >= definitionStart && budget.bytes-definitionStart > maxLoadedDefinitionBytes {
			loadedConsiderViolation(&budget, loadedResourceViolation{migration: definition, operation: NoOperation, path: "definition", reason: "definition_bytes"})
		}
	}
	if budget.nodeOverflow || budget.nodes > maxLoadedDefinitionNodes {
		return budget.scan, invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded definition nodes exceed aggregate resource limit"))
	}
	if budget.byteOverflow || budget.bytes > maxLoadedDefinitionSetBytes {
		return budget.scan, invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded definition bytes exceed aggregate resource limit"))
	}
	if budget.best != nil {
		violation := budget.best
		return budget.scan, invalidLoadedState(
			violation.migration,
			violation.operation,
			violation.operationKind,
			fmt.Errorf("loaded definition resource limit exceeded at %s: %s", violation.path, violation.reason),
		)
	}
	return budget.scan, nil
}

func loadedScanOperationResource(budget *loadedResourceBudget, migration Migration, index int, operation Operation) {
	budget.scan.operations++
	if budget.nodeOverflow || isNilOperation(operation) {
		return
	}
	// Reject unknown dynamic operation types at the typed snapshot boundary
	// without invoking any methods on an embedding wrapper while scanning.
	operation = operationValue(operation)
	switch operation.(type) {
	case CreateModel, DeleteModel, RenameModel, AddField, RemoveField, AlterField, AddConstraint, RemoveConstraint, AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany, RunData, RunSQL, RenameField, SeparateDatabaseAndState:
	default:
		return
	}
	kind := operation.Kind()
	wireKind := loadedOperationWireKind(operation)
	loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].kind", index), wireKind, false)
	loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].app_label", index), operation.App(), false)
	switch value := operationValue(operation).(type) {
	case SeparateDatabaseAndState:
		for _, members := range [][]Operation{value.DatabaseOperations, value.StateOperations} {
			loadedConsumeNodes(budget, uint64(len(members)))
			for _, member := range members {
				if budget.nodeOverflow {
					return
				}
				loadedScanOperationResource(budget, migration, index, member)
			}
		}
	case RunSQL:
		for _, list := range [][]SQLStatement{value.Forward, value.Reverse} {
			nodes, size, err := migrationsql.Resources(list)
			if err != nil {
				loadedConsiderViolation(budget, loadedResourceViolation{migration: migration, operation: index, operationKind: kind, path: "run_sql", reason: "statement_resources"})
				return
			}
			loadedConsumeNodes(budget, uint64(nodes))
			loadedConsumeBytes(budget, uint64(size))
		}
	case RunData:
		loadedConsumeString(budget, migration, index, kind, "data.name", value.Key.Name, false)
		loadedConsumeString(budget, migration, index, kind, "data.forward", string(value.Forward), false)
		loadedConsumeString(budget, migration, index, kind, "data.reverse", string(value.Reverse), false)
		loadedConsumeNodes(budget, uint64(len(value.Models)))
		if budget.nodeOverflow {
			return
		}
		for _, model := range value.Models {
			loadedConsumeString(budget, migration, index, kind, "data.models.app_label", model.AppLabel, false)
			loadedConsumeString(budget, migration, index, kind, "data.models.model_name", model.ModelName, false)
		}
	case AddManyToMany:
		loadedScanManyOperation(budget, migration, index, kind, value.ModelName, value.BeforeField, value.Field)
	case RemoveManyToMany:
		loadedScanManyOperation(budget, migration, index, kind, value.ModelName, value.BeforeField, value.Field)
	case RenameManyToMany:
		loadedScanManyOperation(budget, migration, index, kind, value.ModelName, "", value.Before, value.After)
	case AlterManyToMany:
		loadedScanManyOperation(budget, migration, index, kind, value.ModelName, "", value.Before, value.After)
	case RenameModel:
		loadedScanModelResource(budget, migration, index, kind, value.Before)
		loadedScanModelResource(budget, migration, index, kind, value.After)
	case DeleteModel:
		loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].before_model", index), value.BeforeModel, false)
		loadedScanModelResource(budget, migration, index, kind, value.Model)
	case CreateModel:
		loadedScanModelResource(budget, migration, index, kind, value.Model)
	case AddField:
		loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].model_name", index), value.ModelName, false)
		loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].before_field", index), value.BeforeField, false)
		loadedConsumeNodes(budget, 1)
		if budget.nodeOverflow {
			return
		}
		loadedScanFieldResource(budget, migration, index, kind, fmt.Sprintf("operations[%d].field", index), value.Field)
	case RemoveField:
		loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].model_name", index), value.ModelName, false)
		loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].before_field", index), value.BeforeField, false)
		loadedConsumeNodes(budget, 1)
		if budget.nodeOverflow {
			return
		}
		loadedScanFieldResource(budget, migration, index, kind, fmt.Sprintf("operations[%d].field", index), value.Field)
	case AddConstraint:
		loadedScanConstraintOperationResource(budget, migration, index, kind, value.ModelName, value.Constraint)
	case RemoveConstraint:
		loadedScanConstraintOperationResource(budget, migration, index, kind, value.ModelName, value.Constraint)
	case RenameField:
		loadedScanFieldTransition(budget, migration, index, kind, AlterField(value))
	case AlterField:
		loadedScanFieldTransition(budget, migration, index, kind, value)
	}
}

func loadedScanFieldTransition(budget *loadedResourceBudget, migration Migration, index int, kind string, value AlterField) {
	loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].model_name", index), value.ModelName, false)
	loadedConsumeNodes(budget, 2)
	if budget.nodeOverflow {
		return
	}
	loadedScanFieldResource(budget, migration, index, kind, fmt.Sprintf("operations[%d].before", index), value.Before)
	loadedScanFieldResource(budget, migration, index, kind, fmt.Sprintf("operations[%d].after", index), value.After)
}

func loadedOperationWireKind(operation Operation) string {
	switch operation.(type) {
	case SeparateDatabaseAndState, *SeparateDatabaseAndState:
		return "separate_database_and_state"
	case RunData, *RunData:
		return "run_data"
	case RunSQL, *RunSQL:
		return "run_sql"
	case AddManyToMany, *AddManyToMany:
		return "add_many_to_many"
	case RemoveManyToMany, *RemoveManyToMany:
		return "remove_many_to_many"
	case RenameManyToMany, *RenameManyToMany:
		return "rename_many_to_many"
	case AlterManyToMany, *AlterManyToMany:
		return "alter_many_to_many"
	case RenameModel, *RenameModel:
		return "rename_model"
	case DeleteModel, *DeleteModel:
		return "delete_model"
	case CreateModel, *CreateModel:
		return "create_model"
	case AddField, *AddField:
		return "add_field"
	case RemoveField, *RemoveField:
		return "remove_field"
	case AddConstraint, *AddConstraint:
		return "add_constraint"
	case RemoveConstraint, *RemoveConstraint:
		return "remove_constraint"
	case RenameField, *RenameField:
		return "rename_field"
	case AlterField, *AlterField:
		return "alter_field"
	default:
		return ""
	}
}

func loadedScanConstraintOperationResource(budget *loadedResourceBudget, migration Migration, index int, kind, model string, constraint ir.UniqueConstraint) {
	loadedConsumeString(budget, migration, index, kind, fmt.Sprintf("operations[%d].model_name", index), model, false)
	loadedConsumeNodes(budget, 1)
	if !budget.nodeOverflow {
		loadedScanUniqueConstraintResource(budget, migration, index, kind, fmt.Sprintf("operations[%d].constraint", index), constraint)
	}
}

func loadedScanModelResource(budget *loadedResourceBudget, migration Migration, operationIndex int, kind string, model ir.Model) {
	if budget.nodeOverflow {
		return
	}
	prefix := fmt.Sprintf("operations[%d].model", operationIndex)
	loadedConsumeNodes(budget, 1)
	if budget.nodeOverflow {
		return
	}
	loadedConsumeString(budget, migration, operationIndex, kind, prefix+".name", model.Name, false)
	loadedConsumeString(budget, migration, operationIndex, kind, prefix+".go_name", model.GoName, false)
	loadedConsumeString(budget, migration, operationIndex, kind, prefix+".db_table", model.DBTable, false)
	if len(model.UniqueConstraints) > maxLoadedConstraintsPerCreateModel {
		loadedConsiderViolation(budget, loadedResourceViolation{migration: migration, operation: operationIndex, operationKind: kind, path: prefix + ".unique_constraints", reason: "constraint_count"})
		return
	}
	if len(model.Fields) > maxLoadedFieldsPerCreateModel || len(model.ManyToMany) > maxLoadedFieldsPerCreateModel-len(model.Fields) {
		loadedConsiderViolation(budget, loadedResourceViolation{migration: migration, operation: operationIndex, operationKind: kind, path: prefix + ".fields", reason: "field_count"})
		return
	}
	for _, field := range model.ManyToMany {
		loadedScanManyOperation(budget, migration, operationIndex, kind, "", "", field)
		if budget.nodeOverflow {
			return
		}
	}
	loadedConsumeNodes(budget, uint64(len(model.Fields)))
	if budget.nodeOverflow {
		return
	}
	for index := range model.Fields {
		if budget.nodeOverflow {
			return
		}
		loadedScanFieldResource(budget, migration, operationIndex, kind, fmt.Sprintf("%s.fields[%d]", prefix, index), model.Fields[index])
	}
	loadedConsumeNodes(budget, uint64(len(model.UniqueConstraints)))
	if budget.nodeOverflow {
		return
	}
	for index, constraint := range model.UniqueConstraints {
		path := fmt.Sprintf("%s.unique_constraints[%d]", prefix, index)
		loadedScanUniqueConstraintResource(budget, migration, operationIndex, kind, path, constraint)
		if budget.nodeOverflow {
			return
		}
	}
}

func loadedScanUniqueConstraintResource(budget *loadedResourceBudget, migration Migration, operationIndex int, kind, path string, constraint ir.UniqueConstraint) {
	loadedConsumeString(budget, migration, operationIndex, kind, path+".name", constraint.Name, false)
	if len(constraint.Fields) > maxLoadedFieldsPerCreateModel {
		loadedConsiderViolation(budget, loadedResourceViolation{migration: migration, operation: operationIndex, operationKind: kind, path: path + ".fields", reason: "constraint_member_count"})
		return
	}
	loadedConsumeNodes(budget, uint64(len(constraint.Fields)))
	if budget.nodeOverflow {
		return
	}
	for index, name := range constraint.Fields {
		loadedConsumeString(budget, migration, operationIndex, kind, fmt.Sprintf("%s.fields[%d]", path, index), name, false)
	}
}

func loadedScanFieldResource(budget *loadedResourceBudget, migration Migration, operationIndex int, kind, path string, field ir.Field) {
	budget.scan.fields++
	if budget.nodeOverflow {
		return
	}
	loadedConsumeString(budget, migration, operationIndex, kind, path+".name", field.Name, false)
	loadedConsumeString(budget, migration, operationIndex, kind, path+".go_name", field.GoName, false)
	loadedConsumeString(budget, migration, operationIndex, kind, path+".column", field.Column, false)
	loadedConsumeString(budget, migration, operationIndex, kind, path+".kind", string(field.Kind), false)
	loadedConsumeString(budget, migration, operationIndex, kind, path+".width_field", field.WidthField, false)
	loadedConsumeString(budget, migration, operationIndex, kind, path+".height_field", field.HeightField, false)
	if field.Default != nil {
		loadedConsumeNodes(budget, 1)
		if budget.nodeOverflow {
			return
		}
		loadedConsumeString(budget, migration, operationIndex, kind, path+".default.kind", string(field.Default.Kind), false)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".default.string", field.Default.String, true)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".default.time", field.Default.Time, true)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".default.date", field.Default.Date, true)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".default.datetime", field.Default.DateTime, true)
	}
	loadedConsumeNodes(budget, uint64(len(field.Choices))*2)
	if budget.nodeOverflow {
		return
	}
	for index, choice := range field.Choices {
		prefix := fmt.Sprintf("%s.choices[%d]", path, index)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".label", choice.Label, true)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".value.kind", string(choice.Value.Kind), false)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".value.string", choice.Value.String, true)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".value.time", choice.Value.Time, true)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".value.date", choice.Value.Date, true)
		loadedConsumeString(budget, migration, operationIndex, kind, prefix+".value.datetime", choice.Value.DateTime, true)
	}
	if field.Relation != nil {
		loadedConsumeNodes(budget, 3)
		if budget.nodeOverflow {
			return
		}
		loadedConsumeString(budget, migration, operationIndex, kind, path+".relation.target.app_label", field.Relation.Target.AppLabel, false)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".relation.target.model_name", field.Relation.Target.ModelName, false)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".relation.cardinality", string(field.Relation.Cardinality), false)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".relation.reverse.name", field.Relation.Reverse.Name, false)
		loadedConsumeString(budget, migration, operationIndex, kind, path+".relation.on_delete", string(field.Relation.OnDelete), false)
	}
}

func loadedConsumeNodes(budget *loadedResourceBudget, count uint64) {
	if budget.nodeOverflow || count > uint64(maxLoadedDefinitionNodes)-budget.nodes {
		budget.nodeOverflow = true
		return
	}
	budget.nodes += count
}

func loadedConsumeString(
	budget *loadedResourceBudget,
	migration Migration,
	operationIndex int,
	operationKind, path, value string,
	payload bool,
) {
	if payload {
		if len(value) > maxLoadedDefinitionBytes {
			loadedConsiderViolation(budget, loadedResourceViolation{migration: migration, operation: operationIndex, operationKind: operationKind, path: path, reason: "payload_bytes"})
		}
	}
	loadedConsumeBytes(budget, uint64(len(value)))
}

func loadedConsumeBytes(budget *loadedResourceBudget, count uint64) {
	if budget.byteOverflow || count > uint64(maxLoadedDefinitionSetBytes)-budget.bytes {
		budget.byteOverflow = true
		return
	}
	budget.bytes += count
}

func loadedConsiderViolation(budget *loadedResourceBudget, candidate loadedResourceViolation) {
	if budget.best == nil || loadedResourceViolationLess(candidate, *budget.best) {
		copy := candidate
		budget.best = &copy
	}
}

func loadedResourceViolationLess(left, right loadedResourceViolation) bool {
	if left.migration.Key() != right.migration.Key() {
		return migrationKeyLess(left.migration.Key(), right.migration.Key())
	}
	if left.operation != right.operation {
		return left.operation < right.operation
	}
	if left.path != right.path {
		return left.path < right.path
	}
	return left.reason < right.reason
}
