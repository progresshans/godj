package orm

import "context"

// The row retains only its validated model graph after the batch completes.
// Every reader receives fresh handles over that immutable snapshot.
type namedModelRow[M any] struct {
	owner     *RelatedSelectQuery[M]
	projected projectedRelatedRow[M]
	value     relatedSelectedValue[M]
}

// NamedRelations returns the original model with its joined and prefetched relations.
// A plain model or DTO projection has no requested graph. The result uses the
// original backend and cannot outlive a borrowed session.
func NamedRelations[M, R any](ctx context.Context, row NamedRow[M, R]) (*RelatedSelected[M], bool, error) {
	if interfaceIsNil(ctx) {
		return nil, false, invalidTerminalContext()
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	if row.graph == nil {
		return nil, false, nil
	}
	selected, ok := row.graph.(*namedModelRow[M])
	if !ok || selected == nil {
		return nil, false, invalidResultBuilder("named relation graph belongs to another model")
	}
	owner := selected.owner
	if err := validateQuerySession(ctx, owner.backend); err != nil {
		return nil, false, err
	}
	graph, err := owner.cloneSelection(selected.value)
	graph, err = sessionReadResult(ctx, owner.backend, graph, joinContextErr(err, ctx))
	return graph, err == nil, err
}

func (q RelatedSelectQuery[M]) annotationSource(M, M) (annotationInput[M, M], error) {
	if q.configurationErr != nil {
		return annotationInput[M, M]{}, q.configurationErr
	}
	if q.evaluation == nil || len(q.targets) == 0 {
		return annotationInput[M, M]{}, relationInvalidPlan("named eager query is unbound")
	}
	input, err := q.modelSource().annotationSource(*new(M), *new(M))
	input.origin.validate = q.validateTerminal
	return input, err
}

func (q PrefetchQuery[M]) annotationSource(M, M) (annotationInput[M, M], error) {
	if q.configurationErr != nil {
		return annotationInput[M, M]{}, q.configurationErr
	}
	if q.evaluation == nil || len(q.selections) == 0 {
		return annotationInput[M, M]{}, relationInvalidPlan("named prefetch query is unbound")
	}
	input, err := q.modelSource().annotationSource(*new(M), *new(M))
	input.origin.validate = q.validate
	return input, err
}

// SelectRelatedNamed extends a model annotation with single-valued joins.
// Existing column handles, filters, order, bounds and the backend stay bound
// to the original query. Plain DTO projections cannot acquire model caches.
func SelectRelatedNamed[M any](named NamedQuery[M, M], selections ...RelatedSelection[M]) (NamedQuery[M, M], error) {
	source, err := namedModelSource(named)
	if err != nil {
		return NamedQuery[M, M]{}, err
	}
	return withNamedGraph(named, SelectRelated(source, selections...))
}

// PrefetchRelatedNamed batches children of the returned named model rows.
func PrefetchRelatedNamed[M any](named NamedQuery[M, M], selections ...PrefetchSelection[M]) (NamedQuery[M, M], error) {
	source, err := namedModelSource(named)
	if err != nil {
		return NamedQuery[M, M]{}, err
	}
	return withNamedGraph(named, PrefetchRelated(source, selections...))
}

func namedModelSource[M any](named NamedQuery[M, M]) (QuerySet[M], error) {
	if err := named.ConfigurationError(); err != nil {
		return QuerySet[M]{}, err
	}
	source, ok := named.input.model.(*QuerySet[M])
	if !ok || source == nil {
		return QuerySet[M]{}, invalidResultBuilder("related loading requires model rows")
	}
	return *source, nil
}

func withNamedGraph[M any](named NamedQuery[M, M], source AnnotationSource[M, M]) (NamedQuery[M, M], error) {
	input, err := namedInput(source)
	if err != nil {
		return NamedQuery[M, M]{}, err
	}
	if bound := named.input.bound; bound != nil && (bound.snapshot != input.bound.snapshot || bound.identity != input.bound.identity) {
		return NamedQuery[M, M]{}, relationInvalidPlan("named relation selectors belong to another source binding")
	}
	input.plan, input.bindings = named.input.plan, named.input.bindings
	return newNamedQuery(input)
}

// Each model creates its own decoder and relation graph. The generic named
// result layer only needs base cells, an opaque graph and a completion hook.
type namedBaseBatch[R any] struct {
	next   func() (resultDecoder[R], any)
	finish func(context.Context) error
}

func namedRelationBatch[M any](owner *RelatedSelectQuery[M], decode func(*namedModelRow[M]) resultDecoder[M]) namedBaseBatch[M] {
	var rows []*namedModelRow[M]
	return namedBaseBatch[M]{
		next: func() (resultDecoder[M], any) {
			row := &namedModelRow[M]{owner: owner}
			rows = append(rows, row)
			return decode(row), row
		},
		finish: func(ctx context.Context) error {
			projected := make([]projectedRelatedRow[M], len(rows))
			for i, row := range rows {
				projected[i] = row.projected
			}
			values, err := owner.prepareProjectedRows(ctx, projected, selectedCardinality{})
			if err != nil {
				return err
			}
			for i, row := range rows {
				row.value, row.projected = values[i], projectedRelatedRow[M]{}
			}
			return nil
		},
	}
}
