package orm

import "context"

// The row retains only its validated model graph after the batch completes.
// Every reader receives fresh handles over that immutable snapshot.
type namedModelRow[M any] struct {
	owner     *RelatedSelectQuery[M]
	projected projectedRelatedRow[M]
	value     relatedSelectedValue[M]
}

// Related returns the original model with its joined and prefetched relations.
// A plain model or DTO projection has no requested graph. The result uses the
// original backend and cannot outlive a borrowed session.
func (row NamedRow[M, R]) Related(ctx context.Context) (*RelatedSelected[M], bool, error) {
	if interfaceIsNil(ctx) {
		return nil, false, invalidTerminalContext()
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	if row.graph == nil {
		return nil, false, nil
	}
	owner := row.graph.owner
	if err := validateQuerySession(ctx, owner.backend); err != nil {
		return nil, false, err
	}
	graph, err := owner.cloneSelection(row.graph.value)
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
	if named.input.model == nil {
		return QuerySet[M]{}, invalidResultBuilder("related loading requires model rows")
	}
	return *named.input.model, nil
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

func namedRelationBatch[M, R any](owner *RelatedSelectQuery[M], decode func(*namedModelRow[M]) resultDecoder[NamedRow[M, R]]) resultBatch[NamedRow[M, R]] {
	var rows []*namedModelRow[M]
	return resultBatch[NamedRow[M, R]]{
		decoder: func() resultDecoder[NamedRow[M, R]] {
			row := &namedModelRow[M]{owner: owner}
			rows = append(rows, row)
			return decode(row)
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
