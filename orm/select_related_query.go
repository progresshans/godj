package orm

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"slices"

	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/query"
)

// RelatedSelectQuery evaluates the selected single-valued target tree in one rowset. Its
// cache is independent of the source QuerySet and retains concrete target types.
type RelatedSelectQuery[S any] struct {
	backend          db.Queryer
	plan             query.Plan
	prepared         *preparedModel
	binding          BoundModel[S]
	sourceDescriptor ProjectionDescriptor[S]
	targets          []preparedRelatedSelection[S]
	evaluation       *evaluationState[relatedSelectedValue[S]]
	materialization  *queryMaterialization[S]
	nodes            int
	configurationErr error
	marker           [0]func(S)
}
type relatedSelectedValue[S any] struct {
	source      S
	targets     []cachedRelatedTarget
	collections map[string]cachedPrefetch
}

// SelectRelated prepares one or more targets without evaluating the source.
// Errors stay on the query so terminals can apply context precedence.
func SelectRelated[S any](source QuerySet[S], selections ...RelatedSelection[S]) RelatedSelectQuery[S] {
	result := RelatedSelectQuery[S]{backend: source.backend, plan: source.plan, prepared: source.prepared, evaluation: newEvaluationState[relatedSelectedValue[S]](), materialization: source.materialization}
	if source.configurationErr != nil {
		return result.WithConfigurationError(source.configurationErr)
	}
	if len(selections) == 0 {
		return result.WithConfigurationError(relationInvalidPlan("related selection requires at least one target"))
	}
	if len(source.plan.RelationProjections()) != 0 {
		return result.WithConfigurationError(relationInvalidPlan("source QuerySet already contains eager projections"))
	}
	remaining := MaximumRelatedSelectionNodes
	if source.materialization != nil {
		remaining -= source.materialization.nodeBudget()
	}
	before := remaining
	targets, err := prepareSelectionSet(selections, 1, &remaining)
	if err != nil {
		return result.WithConfigurationError(err)
	}
	result.targets = targets
	result.nodes = before - remaining
	if source.materialization != nil && len(source.materialization.targets) > 0 {
		result.targets, err = mergeSelectionSet(append(append([]preparedRelatedSelection[S](nil), source.materialization.targets...), targets...))
		if err != nil {
			return result.WithConfigurationError(err)
		}
		result.nodes += source.materialization.eagerNodes
		result.materialization = &queryMaterialization[S]{binding: source.materialization.binding, selections: source.materialization.selections}
	}
	for index, target := range targets {
		path := target.path()
		if index == 0 {
			result.binding = path.source
			result.sourceDescriptor = path.sourceDescriptor
		}
		if path.source.snapshot != result.binding.snapshot || path.source.identity != result.binding.identity || reflect.TypeOf(path.sourceDescriptor) != reflect.TypeOf(result.sourceDescriptor) {
			return result.WithConfigurationError(relationInvalidPlan("selected targets do not share one source binding"))
		}
	}
	if source.materialization != nil && (source.materialization.binding.snapshot != result.binding.snapshot || source.materialization.binding.identity != result.binding.identity) {
		return result.WithConfigurationError(relationInvalidPlan("eager query prefetch configuration belongs to another source binding"))
	}
	if source.evaluation == nil || source.prepared == nil || descriptorIsNil(source.descriptor) || reflect.TypeOf(source.descriptor) != reflect.TypeOf(result.sourceDescriptor) || !reflect.DeepEqual(source.prepared.metadata, result.binding.model) || source.plan.Table() != result.binding.model.DBTable || !reflect.DeepEqual(source.plan.SourceFields(), modelFieldReferences(result.binding.model)) {
		return result.WithConfigurationError(relationInvalidPlan("source QuerySet does not match the selected source binding"))
	}
	var projections []query.RelationProjection
	for _, target := range result.targets {
		items, err := target.projections(nil)
		if err != nil {
			return result.WithConfigurationError(err)
		}
		projections = append(projections, items...)
	}
	plan, err := source.plan.WithRelationProjections(projections...)
	if err != nil {
		return result.WithConfigurationError(err)
	}
	result.plan = plan
	return result
}

// Select starts with this bound target and may include other target types from
// the same source. All combinations use SelectRelated's common runtime.
func (selection RelatedSelect[S, T]) Select(source QuerySet[S], others ...RelatedSelection[S]) RelatedSelectQuery[S] {
	targets := make([]RelatedSelection[S], 0, len(others)+1)
	targets = append(targets, selection)
	targets = append(targets, others...)
	return SelectRelated(source, targets...)
}
func (q RelatedSelectQuery[S]) Plan() query.Plan    { return q.plan }
func (q RelatedSelectQuery[S]) Backend() db.Queryer { return q.backend }

// WithSourceBinding seals a generated object/facade query to its own project
// source. A raw QuerySet alone has no project snapshot with which to compare a
// selector, so the generated boundary supplies that ownership explicitly.
func (q RelatedSelectQuery[S]) WithSourceBinding(source BoundModel[S]) RelatedSelectQuery[S] {
	if q.configurationErr != nil {
		return q
	}
	if err := validateObjectBoundModel(source); err != nil {
		return q.WithConfigurationError(err)
	}
	if q.binding.snapshot != source.snapshot || q.binding.identity != source.identity || reflect.TypeOf(q.sourceDescriptor) != reflect.TypeOf(source.objectDescriptor) {
		return q.WithConfigurationError(relationInvalidPlan("selected query belongs to another source binding"))
	}
	return q
}
func (q RelatedSelectQuery[S]) ConfigurationError() error { return q.configurationErr }
func (q RelatedSelectQuery[S]) WithConfigurationError(err error) RelatedSelectQuery[S] {
	if err != nil {
		q.configurationErr = err
	}
	return q
}

type selectedRelatedCache struct {
	projection query.RelationProjection
	related    any
}

// RelatedSelected owns a source clone and independent, typed target caches.
// Copying the struct does not transfer its ownership.
type RelatedSelected[S any] struct {
	source           S
	backend          db.Queryer
	binding          BoundModel[S]
	sourceDescriptor ModelDescriptor[S]
	targets          map[string]selectedRelatedCache
	collections      map[string]cachedPrefetch
	_self            *RelatedSelected[S]
	marker           [0]func(S)
}

func (s *RelatedSelected[S]) validate() error {
	if s == nil || s._self != s || interfaceIsNil(s.sourceDescriptor) || interfaceIsNil(s.backend) {
		return relationInvalidPlan("related selected result is nil, zero, or copied")
	}
	for name, target := range s.targets {
		if name != target.projection.TerminalHop().Accessor() || interfaceIsNil(target.related) {
			return relationInvalidPlan("related selected target cache is invalid")
		}
	}
	return validateQuerySession(context.Background(), s.backend)
}

// ValidateSourceBinding protects generated graph wrappers from a same-shaped
// model belonging to a different sealed project snapshot.
func (s *RelatedSelected[S]) ValidateSourceBinding(source BoundModel[S]) error {
	if err := s.validate(); err != nil {
		return err
	}
	if err := validateObjectBoundModel(source); err != nil {
		return err
	}
	if s.binding.snapshot != source.snapshot || s.binding.identity != source.identity || reflect.TypeOf(s.sourceDescriptor) != reflect.TypeOf(source.objectDescriptor) {
		return relationInvalidPlan("selected graph belongs to another source binding")
	}
	return nil
}

// Backend retains the graph's original backend identity, including lazy edges.
// During a batch callback its context selects execution affinity at ORM I/O
// boundaries; retaining a graph never changes its root or session lifetime.
func (s *RelatedSelected[S]) Backend() (db.Queryer, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	return s.backend, nil
}
func (s *RelatedSelected[S]) Source() (S, error) {
	var zero S
	if err := s.validate(); err != nil {
		return zero, err
	}
	value := s.sourceDescriptor.CloneModel(s.source)
	return sessionReadResult(context.Background(), s.backend, value, nil)
}

// HasSelection lets generated object bridges preserve lazy caches for targets
// that were not selected. It validates ownership before exposing membership.
func (s *RelatedSelected[S]) HasSelection(path string) (bool, error) {
	if err := s.validate(); err != nil {
		return false, err
	}
	_, ok := s.targets[path]
	return ok, nil
}

func (q RelatedSelectQuery[S]) validateTerminal(ctx context.Context) error {
	if interfaceIsNil(ctx) {
		return relationInvalidPlan("context is nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if q.configurationErr != nil {
		return q.configurationErr
	}
	if interfaceIsNil(q.backend) {
		return relationBackendInvalidPlan("backend is nil")
	}
	if q.evaluation == nil || len(q.targets) == 0 {
		return relationInvalidPlan("related select evaluation is unbound")
	}
	if err := validateObjectBoundModel(q.binding); err != nil {
		return err
	}
	if q.materialization != nil {
		if q.materialization.binding.snapshot != q.binding.snapshot || q.materialization.binding.identity != q.binding.identity {
			return relationInvalidPlan("eager prefetch binding changed")
		}
		for _, selection := range q.materialization.selections {
			if err := selection.validate(); err != nil {
				return err
			}
		}
	}
	descriptor, err := projectionDescriptorFor(q.binding)
	if err != nil {
		return err
	}
	if reflect.TypeOf(descriptor) != reflect.TypeOf(q.sourceDescriptor) {
		return relationInvalidPlan("selected source descriptor changed")
	}
	projections := q.plan.RelationProjections()
	if q.plan.Table() != q.binding.model.DBTable || !reflect.DeepEqual(q.plan.SourceFields(), modelFieldReferences(q.binding.model)) {
		return relationInvalidPlan("related select query plan is zero or changed")
	}
	var expected []query.RelationProjection
	for _, target := range q.targets {
		if interfaceIsNil(target) {
			return relationInvalidPlan("selected target is nil")
		}
		if err := target.validate(); err != nil {
			return err
		}
		path := target.path()
		if path.source.snapshot != q.binding.snapshot || path.source.identity != q.binding.identity || reflect.TypeOf(path.sourceDescriptor) != reflect.TypeOf(q.sourceDescriptor) {
			return relationInvalidPlan("selected projection or binding changed")
		}
	}
	for _, target := range q.targets {
		items, err := target.projections(nil)
		if err != nil {
			return err
		}
		expected = append(expected, items...)
	}
	if len(projections) != len(expected) {
		return relationInvalidPlan("selected projection roster changed")
	}
	for i, projection := range projections {
		if !projection.Equal(expected[i]) {
			return relationInvalidPlan("selected projection route changed")
		}
	}
	return validateQuerySession(ctx, q.backend)
}

func (q RelatedSelectQuery[S]) All(ctx context.Context) ([]*RelatedSelected[S], error) {
	if err := q.validateTerminal(ctx); err != nil {
		return nil, err
	}
	values, err := q.evaluation.evaluate(ctx, func(ctx context.Context) ([]relatedSelectedValue[S], error) {
		values, err := q.scan(ctx, q.plan, 0)
		if err == nil {
			err = ctx.Err()
		}
		return values, err
	})
	if err != nil {
		return nil, err
	}
	result := make([]*RelatedSelected[S], len(values))
	for index, value := range values {
		result[index], err = q.cloneSelection(value)
		if err != nil {
			return nil, err
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return sessionReadResult(ctx, q.backend, result, nil)
}
func (q RelatedSelectQuery[S]) First(ctx context.Context) (*RelatedSelected[S], bool, error) {
	if err := q.validateTerminal(ctx); err != nil {
		return nil, false, err
	}
	if len(q.plan.Orderings()) == 0 {
		return nil, false, &query.Error{Category: query.CategoryQuery, Code: query.CodeUnorderedQuery, Detail: "First requires an explicit ordering"}
	}
	values, ready := q.evaluation.cachedValues()
	if !ready {
		var err error
		values, err = q.scan(ctx, planWithMaximumRows(q.plan, 1), 1)
		if err != nil {
			return nil, false, err
		}
	}
	if len(values) == 0 {
		_, err := sessionReadResult(ctx, q.backend, struct{}{}, ctx.Err())
		return nil, false, err
	}
	result, err := q.cloneSelection(values[0])
	if err != nil {
		return nil, false, err
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	result, err = sessionReadResult(ctx, q.backend, result, nil)
	return result, err == nil, err
}
func (q RelatedSelectQuery[S]) Count(ctx context.Context) (int64, error) {
	if err := q.validateTerminal(ctx); err != nil {
		return 0, err
	}
	if values, ready := q.evaluation.cachedValues(); ready {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		return sessionReadResult(ctx, q.backend, int64(len(values)), nil)
	}
	return newQuerySet[S](q.backend, q.sourceDescriptor, q.plan.WithoutRelationProjections(), q.prepared).Count(ctx)
}

type projectedRelatedRow[S any] struct {
	source   S
	key      query.Value
	presence ProjectionPresence
	targets  []projectedRelatedTarget[S]
}

func (q RelatedSelectQuery[S]) scan(ctx context.Context, plan query.Plan, maximum int) ([]relatedSelectedValue[S], error) {
	return q.scanWindow(ctx, plan, 0, maximum)
}

func (q RelatedSelectQuery[S]) scanWindow(ctx context.Context, plan query.Plan, skip, maximum int) ([]relatedSelectedValue[S], error) {
	values, _, err := q.scanProjected(ctx, plan, skip, maximum, nil, "")
	return values, err
}

// decodeProjectedRow copies all driver-owned storage before the transport moves.
func (q RelatedSelectQuery[S]) decodeProjectedRow(ctx context.Context, row db.Row, sourceColumns int, ownerKeys []int64, ownerField string) (projectedRelatedRow[S], int64, error) {
	var zero projectedRelatedRow[S]
	if err := ctx.Err(); err != nil {
		return zero, 0, err
	}
	sourceScan := q.sourceDescriptor.NewProjectionScan()
	if interfaceIsNil(sourceScan) {
		return zero, 0, relationInvalidPlan("projection descriptor returned a nil scan")
	}
	sourceDestinations := sourceScan.Destinations()
	if !validProjectionDestinations(sourceDestinations, sourceColumns) {
		return zero, 0, relationInvalidPlan("source projection scan destinations do not match selected columns")
	}
	destinations, scans, err := q.targetScans(sourceDestinations)
	if err != nil {
		return zero, 0, err
	}
	var owner sql.NullInt64
	if ownerField != "" {
		destinations = append(destinations, &owner)
	}
	if err := row.Scan(destinations...); err != nil {
		return zero, 0, fmt.Errorf("scan relation projection row: %w", err)
	}
	if ownerField != "" {
		if _, present := slices.BinarySearch(ownerKeys, owner.Int64); !owner.Valid || !present {
			return zero, 0, &query.Error{Category: query.CategoryQuery, Code: query.CodeInvalidPlan, Field: ownerField, Detail: "prefetch target row is outside its requested owner batch"}
		}
	}
	source, key, presence := sourceScan.Decode()
	if ownerField != "" {
		if err := validatePrefetchModelProjection(q.sourceDescriptor, source, key, presence); err != nil {
			return zero, 0, err
		}
	}
	result := projectedRelatedRow[S]{source: q.sourceDescriptor.CloneModel(source), key: key, presence: presence, targets: snapshotTargets(scans)}
	return result, owner.Int64, nil
}

func (q RelatedSelectQuery[S]) targetScans(source []any) ([]any, []relatedTargetScan[S], error) {
	destinations := slices.Clone(source)
	scans := make([]relatedTargetScan[S], len(q.targets))
	for index, target := range q.targets {
		scans[index] = target.newScan()
		if interfaceIsNil(scans[index]) {
			return nil, nil, relationInvalidPlan("projection descriptor returned a nil scan")
		}
		cells := scans[index].destinations()
		if !validProjectionDestinations(cells, target.columnCount()) {
			return nil, nil, relationInvalidPlan("target projection scan destinations do not match selected columns")
		}
		destinations = append(destinations, cells...)
	}
	return destinations, scans, nil
}

func snapshotTargets[S any](scans []relatedTargetScan[S]) []projectedRelatedTarget[S] {
	targets := make([]projectedRelatedTarget[S], len(scans))
	for index, scan := range scans {
		targets[index] = scan.snapshot()
	}
	return targets
}

func (q RelatedSelectQuery[S]) prepareProjectedRows(ctx context.Context, projected []projectedRelatedRow[S], seen selectedCardinality) ([]relatedSelectedValue[S], error) {
	values := make([]relatedSelectedValue[S], len(projected))
	for index, row := range projected {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if row.presence != ProjectionPresent || row.key.IsNull() {
			return nil, relationInvalidPlan("source projection did not decode one present model")
		}
		if _, ok := row.key.Integer(); !ok {
			return nil, relationInvalidPlan("source projection returned a non-integer primary key")
		}
		value := relatedSelectedValue[S]{source: q.sourceDescriptor.CloneModel(row.source), targets: make([]cachedRelatedTarget, len(row.targets))}
		for index, target := range row.targets {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			ready, err := target.validate(row.source, seen, "")
			if err != nil {
				return nil, err
			}
			value.targets[index] = ready
		}
		values[index] = value
	}
	if q.materialization != nil {
		if err := loadPrefetchValues(ctx, q.backend, values, q.materialization.selections); err != nil {
			return nil, err
		}
	}
	return sessionReadResult(ctx, q.backend, values, ctx.Err())
}

func (q RelatedSelectQuery[S]) scanProjected(ctx context.Context, plan query.Plan, skip, maximum int, ownerKeys []int64, ownerField string) ([]relatedSelectedValue[S], []int64, error) {
	rows, err := openQueryRows(ctx, q.backend, plan)
	if err != nil {
		return nil, nil, err
	}
	lifecycle := rowsLifecycle{rows: rows}
	defer lifecycle.close()
	projected := make([]projectedRelatedRow[S], 0)
	owners := make([]int64, 0)
	sourceColumns := len(plan.SourceFields())
	for (maximum == 0 || len(projected) < maximum) && rows.Next() {
		if err = ctx.Err(); err != nil {
			break
		}
		if skip > 0 {
			skip--
			continue
		}
		var row projectedRelatedRow[S]
		var owner int64
		row, owner, err = q.decodeProjectedRow(ctx, rows, sourceColumns, ownerKeys, ownerField)
		if err != nil {
			break
		}
		projected = append(projected, row)
		if ownerField != "" {
			owners = append(owners, owner)
		}
	}
	if err = lifecycle.finish(ctx, err); err != nil {
		return nil, nil, err
	}
	values, err := q.prepareProjectedRows(ctx, projected, selectedCardinality{})
	if err != nil {
		return nil, nil, err
	}
	return values, owners, nil
}

func validProjectionDestinations(destinations []any, expected int) bool {
	if len(destinations) != expected {
		return false
	}
	for _, destination := range destinations {
		if interfaceIsNil(destination) {
			return false
		}
	}
	return true
}
func (q RelatedSelectQuery[S]) cloneSelection(value relatedSelectedValue[S]) (*RelatedSelected[S], error) {
	return cloneRelatedSelection(q.backend, q.binding, q.sourceDescriptor, value)
}
func cloneRelatedSelection[S any](backend db.Queryer, binding BoundModel[S], descriptor ModelDescriptor[S], value relatedSelectedValue[S]) (*RelatedSelected[S], error) {
	collections := make(map[string]cachedPrefetch, len(value.collections))
	for name, collection := range value.collections {
		cloned, err := collection.clone()
		if err != nil {
			return nil, err
		}
		collections[name] = cloned
	}
	value.source, value.collections = descriptor.CloneModel(value.source), collections
	return selectionFromOwnedValue(backend, binding, descriptor, value), nil
}

func selectionFromOwnedValue[S any](backend db.Queryer, binding BoundModel[S], descriptor ModelDescriptor[S], value relatedSelectedValue[S]) *RelatedSelected[S] {
	selected := &RelatedSelected[S]{source: value.source, backend: backend, binding: binding, sourceDescriptor: descriptor, targets: make(map[string]selectedRelatedCache, len(value.targets)), collections: value.collections}
	for _, target := range value.targets {
		projection := target.projection()
		selected.targets[projection.TerminalHop().Accessor()] = selectedRelatedCache{projection: projection, related: target.relatedObject(backend)}
	}
	selected._self = selected
	return selected
}
