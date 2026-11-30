package migrations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/progresshans/godj/internal/migrationgraph"
	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/migrations/backend"
	"github.com/progresshans/godj/schema/ir"
)

type lifecycleRequestKind uint8

const (
	lifecycleRequestLatest lifecycleRequestKind = iota + 1
	lifecycleRequestTargeted
)

// LifecycleRequest is an immutable tagged request for a complete migration
// lifecycle. Construct one with LatestLifecycleRequest or
// TargetedLifecycleRequest; its zero value is deliberately invalid.
type LifecycleRequest struct {
	kind    lifecycleRequestKind
	targets []Target
}

// LatestLifecycleRequest requests every same-app leaf of the loaded migration
// graph and therefore converges all known applications to their latest state.
func LatestLifecycleRequest() LifecycleRequest {
	return LifecycleRequest{kind: lifecycleRequestLatest}
}

// TargetedLifecycleRequest preserves the caller's target order while copying
// the complete request representation before it can be retained.
func TargetedLifecycleRequest(first Target, rest ...Target) LifecycleRequest {
	targets := make([]Target, 1, len(rest)+1)
	targets[0] = first
	targets = append(targets, rest...)
	return LifecycleRequest{kind: lifecycleRequestTargeted, targets: targets}
}

const lifecycleCleanupTimeout = 5 * time.Second

// Migrate reads one revision-bound history snapshot from an opaque loader
// publication, validates and plans the complete lifecycle, then executes each
// migration in its own fenced transaction.
func (e Executor) Migrate(
	ctx context.Context,
	loaded LoadedDefinitionSet,
	request LifecycleRequest,
) (resultState ProjectState, resultErr error) {
	prepared, resultState, resultErr := e.prepareLoadedLifecycle(ctx, loaded, request)
	if !isNilInterface(prepared.session) {
		defer func() {
			resultErr = closeLoadedLifecycleSession(ctx, prepared.session, resultErr)
		}()
	}
	if resultErr != nil {
		return resultState, resultErr
	}
	return e.executePreparedLifecycle(ctx, prepared)
}

// Plan reads and validates the same revision-bound history snapshot as
// Migrate, but never opens a migration transaction. The returned steps are a
// detached observation, not execution authority; a later Migrate call always
// opens a fresh session and replans from current durable history.
func (e Executor) Plan(
	ctx context.Context,
	loaded LoadedDefinitionSet,
	request LifecycleRequest,
) (resultPlan []PlanStep, resultErr error) {
	prepared, _, resultErr := e.prepareLoadedLifecycle(ctx, loaded, request)
	if !isNilInterface(prepared.session) {
		defer func() {
			resultErr = closeLoadedLifecycleSession(ctx, prepared.session, resultErr)
			if resultErr != nil {
				resultPlan = nil
			}
		}()
	}
	if resultErr != nil {
		return nil, resultErr
	}
	resultPlan = make([]PlanStep, len(prepared.steps))
	for index := range prepared.steps {
		resultPlan[index] = prepared.steps[index].step
	}
	return resultPlan, nil
}

type preparedLoadedLifecycle struct {
	session        backend.RevisionFencedSession
	reconstructor  loadedStateReconstructor
	executionState *loadedStateBuilder
	before         ProjectState
	steps          []loadedPlanStep
}

func (e Executor) prepareLoadedLifecycle(
	ctx context.Context,
	loaded LoadedDefinitionSet,
	request LifecycleRequest,
) (prepared preparedLoadedLifecycle, resultState ProjectState, resultErr error) {
	resultState = EmptyProjectState()
	if ctx == nil {
		return prepared, resultState, executionContextError(PlanStep{}, errors.New("context is nil"))
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	requestKind, requestTargetView, err := inspectLifecycleRequest(request)
	if err != nil {
		return prepared, resultState, err
	}
	view, ok := loaded.view()
	if !ok {
		return prepared, resultState, invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded definition set is not initialized"))
	}
	definitions := view.Values

	// Check request-entry resource policy once before copying operation data or
	// opening the backend. The loader's immutable identity graph is reusable;
	// applied history and target plans remain fresh per invocation.
	if err := validateLoadedDefinitionResources(definitions); err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	if err := validateLoadedLifecycleTargets(definitions, requestTargetView); err != nil {
		return prepared, resultState, err
	}
	requestTargets := append([]Target(nil), requestTargetView...)

	// Clone operations once into the invocation-owned reconstructor. Neither
	// backend callbacks nor public inspection views can mutate the publication.
	reconstructor, err := buildLoadedStateReconstructor(ctx, definitions, view.Prepared)
	if err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	if isNilInterface(e.Backend) {
		return prepared, resultState, revisionFenceUnsupportedError(errors.New("backend is nil"))
	}
	fencedBackend := e.Backend

	session, openErr := fencedBackend.OpenRevisionFencedSession(ctx)
	prepared.session = session
	if openErr != nil {
		return prepared, resultState, classifyLifecycleError(openErr, CategoryTransaction, CodeBeginFailed, PlanStep{})
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	if isNilInterface(session) {
		return prepared, resultState, migrationError(
			CategoryTransaction,
			CodeBeginFailed,
			"",
			Migration{},
			NoOperation,
			"",
			errors.New("backend returned a nil revision-fenced session"),
		)
	}

	records, err := session.ReadAppliedMigrations(ctx)
	if err != nil {
		if category, code, ok := backendErrorClass(err); ok {
			return prepared, resultState, migrationError(category, code, "", Migration{}, NoOperation, "", err)
		}
		return prepared, resultState, newRecorderReadError(err)
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	historyTargetCount := len(requestTargets)
	if requestKind == lifecycleRequestLatest {
		historyTargetCount = len(reconstructor.planner.graph.appLeaves())
	}
	if err := validateLoadedHistoryPlanResources(definitions, historyTargetCount, records); err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	keys := make([]MigrationKey, len(records))
	sourceDigests := make(map[MigrationKey]string, len(view.Sources))
	for _, source := range view.Sources {
		sourceDigests[source.Migration] = source.HistoryDigest
	}
	var boundHistory map[MigrationKey]string
	for index, record := range records {
		key := MigrationKey{App: record.App, Name: record.Name}
		keys[index] = key
		if record.HistoryDigest == "" {
			if definition, exists := reconstructor.definitions[key]; exists && needsNewOperationReceipt(definition) {
				return prepared, resultState, migrationError(CategoryHistory, CodeDefinitionHistoryMismatch, "", definition, NoOperation, "", errors.New("this migration requires a definition binding recorded at apply time"))
			}
			continue
		}
		if sourceDigests[key] != record.HistoryDigest {
			return prepared, resultState, migrationError(CategoryHistory, CodeDefinitionHistoryMismatch, "",
				Migration{App: key.App, Name: key.Name}, NoOperation, "",
				errors.New("loaded definition or its dependencies do not match the applied migration"))
		}
		if boundHistory == nil {
			boundHistory = make(map[MigrationKey]string)
		}
		boundHistory[key] = record.HistoryDigest
	}
	for _, definition := range definitions {
		if err := e.Data.validate(definition); err != nil {
			return prepared, resultState, err
		}
	}
	applied, err := NewAppliedState(keys...)
	if err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	// Reuse only the immutable graph. History validation and actual target
	// planning happen after this invocation's exact fenced history read.
	planner := view.Prepared
	if err := planner.CheckHistory(applied); err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	var targets []Target
	switch requestKind {
	case lifecycleRequestLatest:
		leaves := planner.graph.appLeaves()
		targets = make([]Target, len(leaves))
		for index, leaf := range leaves {
			targets[index] = NamedTarget(leaf)
		}
	case lifecycleRequestTargeted:
		targets = requestTargets
	}
	plan, err := planner.Plan(applied, targets...)
	if err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	initialBuilder, err := reconstructor.builderForApplied(ctx, planner, applied)
	if err != nil {
		return prepared, resultState, err
	}
	before, err := initialBuilder.projectState()
	if err != nil {
		return prepared, resultState, invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	resultState = before.Clone()
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}

	// Validate every actual step against one mutable historical builder before
	// opening any migration transaction.
	// Retain only capability requirements and a semantic seal for each step;
	// operation snapshots are regenerated one step at a time after selection.
	dryBuilder := initialBuilder.clone()
	steps, err := reconstructor.dryLoadedPlan(ctx, dryBuilder, plan)
	if err != nil {
		return prepared, resultState, err
	}
	for i := range steps {
		step := &steps[i]
		migration := reconstructor.definitions[step.step.Key]
		if step.step.Direction == DirectionBackward {
			step.historyDigest = boundHistory[step.step.Key]
			if index := irreversibleOperation(migration); index != NoOperation {
				step.step.Irreversible, step.step.IrreversibleOperation = true, index
			}
		} else if needsDefinitionHistory(migration) {
			step.historyDigest = sourceDigests[step.step.Key]
			if _, err := backend.ParseDefinitionHistoryDigest(step.historyDigest); err != nil {
				return prepared, resultState, invalidLoadedState(migration, NoOperation, "", err)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	if err := validateLoadedMigrationCapabilities(ctx, e.Backend, reconstructor, steps); err != nil {
		return prepared, resultState, err
	}
	if err := ctx.Err(); err != nil {
		return prepared, resultState, executionContextError(PlanStep{}, err)
	}
	prepared.reconstructor = reconstructor
	prepared.executionState = initialBuilder
	prepared.before = resultState.Clone()
	prepared.steps = steps
	return prepared, resultState, nil
}

func irreversibleOperation(migration Migration) int {
	for index := len(migration.Operations) - 1; index >= 0; index-- {
		if irreversibleCode(migration.Operations[index]) != "" {
			return index
		}
	}
	return NoOperation
}

func irreversibleCode(operation Operation) ErrorCode {
	var code ErrorCode
	visitSeparatedLeaves(operation, SeparateDatabaseAndState.databaseMembers, DirectionBackward, func(member Operation) bool {
		switch op := member.(type) {
		case RunData:
			if op.Reverse == DataIrreversible {
				code = CodeIrreversibleData
			}
		case RunSQL:
			if op.Reverse == nil {
				code = CodeIrreversibleSQL
			}
		}
		return code == ""
	})
	return code
}

func irreversibleOperationError(migration Migration, index int) *Error {
	op := migration.Operations[index]
	return migrationError(CategoryPlan, irreversibleCode(op), DirectionBackward, migration, index, op.Kind(), errors.New("migration operation has no reverse action"))
}

// These field operations can use historical declarations to rewrite existing
// values on apply or reverse. The loader has normalized operation pointers
// to values in the invocation-owned reconstructor.
func needsNewOperationReceipt(migration Migration) bool {
	for _, op := range migration.Operations {
		switch op.(type) {
		case RunData, RunSQL, SeparateDatabaseAndState, RenameField, DeleteModel, RenameModel:
			return true
		}
	}
	return false
}

func needsDefinitionHistory(migration Migration) bool {
	for _, operation := range migration.Operations {
		switch op := operation.(type) {
		case RunData, RunSQL, SeparateDatabaseAndState, RenameField, DeleteModel, RenameModel:
			return true
		case AlterField:
			if op.Before.Nullable != op.After.Nullable {
				return true
			}
		case AddField:
			if op.Field.Default != nil {
				return true
			}
		case RemoveField:
			if op.Field.Default != nil {
				return true
			}
		}
	}
	return false
}

func (e Executor) executePreparedLifecycle(
	ctx context.Context,
	prepared preparedLoadedLifecycle,
) (ProjectState, error) {
	working := prepared.before.Clone()
	executionBuilder := prepared.executionState
	var err error
	for _, expected := range prepared.steps {
		if err := ctx.Err(); err != nil {
			return working.Clone(), executionContextError(expected.step, err)
		}
		if expected.step.Irreversible {
			migration := prepared.reconstructor.definitions[expected.step.Key]
			return working.Clone(), irreversibleOperationError(migration, expected.step.IrreversibleOperation)
		}
		materialized, materializeErr := prepared.reconstructor.materializeLoadedStep(ctx, executionBuilder, expected.step, true)
		if materializeErr != nil {
			return working.Clone(), materializeErr
		}
		if materialized.requirements != expected.requirements ||
			materialized.seal != expected.seal {
			migration := prepared.reconstructor.definitions[expected.step.Key]
			return working.Clone(), migrationError(
				CategoryState,
				CodeInvalidState,
				expected.step.Direction,
				migration,
				NoOperation,
				"",
				errors.New("loaded migration step changed after whole-plan validation"),
			)
		}
		working, err = executeLoadedFencedMigration(
			ctx,
			prepared.session,
			working,
			materialized,
			expected.historyDigest,
			e.Data,
		)
		if err != nil {
			return working.Clone(), err
		}
	}
	return working.Clone(), nil
}

func closeLoadedLifecycleSession(
	ctx context.Context,
	session backend.RevisionFencedSession,
	primary error,
) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lifecycleCleanupTimeout)
	defer cancel()
	if closeErr := session.Close(cleanupCtx); closeErr != nil {
		secondary := migrationError(
			CategoryTransaction,
			CodeSessionCloseFailed,
			"",
			Migration{},
			NoOperation,
			"",
			closeErr,
		)
		if primary == nil {
			return secondary
		}
		// Keep the lifecycle failure first. errors.Join preserves both causes
		// without mislabeling terminal session cleanup as rollback failure.
		return errors.Join(primary, secondary)
	}
	return primary
}

func validateLoadedMigrationCapabilities(
	ctx context.Context,
	value backend.RevisionFencedBackend,
	reconstructor loadedStateReconstructor,
	steps []loadedPlanStep,
) error {
	firstRequired := -1
	for index := range steps {
		if steps[index].requirements != 0 || steps[index].historyDigest != "" {
			firstRequired = index
			break
		}
	}
	if firstRequired < 0 {
		return nil
	}
	first := steps[firstRequired]
	migration := reconstructor.definitions[first.step.Key]
	if isNilInterface(value) {
		return loadedRelationCapabilityError(
			first.step,
			migration,
			"backend migration capabilities are unavailable",
		)
	}
	capabilities := value.MigrationCapabilities()
	if err := ctx.Err(); err != nil {
		return executionContextError(first.step, err)
	}
	for _, step := range steps {
		missing := firstMissingLoadedRelationCapability(step.requirements, capabilities)
		if missing != "" {
			return loadedRelationCapabilityError(
				step.step,
				reconstructor.definitions[step.step.Key],
				"required relation capability is false: "+missing,
			)
		}
		if step.historyDigest != "" && !capabilities.DefinitionHistory {
			return migrationError(CategoryCapability, CodeUnsupported, step.step.Direction,
				reconstructor.definitions[step.step.Key], NoOperation, "",
				backend.NewCapabilityError("migration_definition_history", "required capability is false: DefinitionHistory", nil))
		}
	}
	return nil
}

func firstMissingLoadedRelationCapability(
	requirements loadedRelationRequirements,
	capabilities backend.MigrationCapabilities,
) string {
	checks := []struct {
		bit       loadedRelationRequirements
		supported bool
		name      string
	}{
		{loadedRequiresCreateModelForeignKeys, capabilities.CreateModelForeignKeys, "CreateModelForeignKeys"},
		{loadedRequiresAddNullableForeignKey, capabilities.AddNullableForeignKey, "AddNullableForeignKey"},
		{loadedRequiresAddRequiredForeignKeyToEmptyTable, capabilities.AddRequiredForeignKeyToEmptyTable, "AddRequiredForeignKeyToEmptyTable"},
		{loadedRequiresRemoveForeignKey, capabilities.RemoveForeignKey, "RemoveForeignKey"},
		{loadedRequiresAlterFieldChoices, capabilities.AlterFieldChoices, "AlterFieldChoices"},
		{loadedRequiresAlterFieldStringSemantics, capabilities.AlterFieldStringSemantics, "AlterFieldStringSemantics"},
		{loadedRequiresAlterFieldBlank, capabilities.AlterFieldBlank, "AlterFieldBlank"},
		{loadedRequiresAlterFieldInputPolicy, capabilities.AlterFieldInputPolicy, "AlterFieldInputPolicy"},
		{loadedRequiresAlterFieldRelation, capabilities.AlterFieldRelation, "AlterFieldRelation"},
		{loadedRequiresAlterFieldDecimalPrecision, capabilities.AlterFieldDecimalPrecision, "AlterFieldDecimalPrecision"},
		{loadedRequiresAlterFieldNullability, capabilities.AlterFieldNullability, "AlterFieldNullability"},
		{loadedRequiresHistoricalData, capabilities.HistoricalData, "HistoricalData"},
		{loadedRequiresRunSQL, capabilities.RunSQL, "RunSQL"},
		{loadedRequiresCatalogCheckpoints, capabilities.CatalogCheckpoints, "CatalogCheckpoints"},
		{loadedRequiresRenameModel, capabilities.RenameModel, "RenameModel"},
		{loadedRequiresDeleteModel, capabilities.DeleteModel, "DeleteModel"},
		{loadedRequiresRenameField, capabilities.RenameField, "RenameField"},
		{loadedRequiresUniqueConstraints, capabilities.UniqueConstraints, "UniqueConstraints"},
		{loadedRequiresColumnIndexes, capabilities.ColumnIndexes, "ColumnIndexes"},
		{loadedRequiresExplicitManyToMany, capabilities.ExplicitManyToMany, "ExplicitManyToMany"},
		{loadedRequiresAutomaticManyToMany, capabilities.AutomaticManyToMany, "AutomaticManyToMany"},
	}
	for _, check := range checks {
		if requirements&check.bit != 0 && !check.supported {
			return check.name
		}
	}
	return ""
}

func loadedRelationCapabilityError(step PlanStep, migration Migration, detail string) *Error {
	return migrationError(
		CategoryCapability,
		CodeUnsupported,
		step.Direction,
		migration,
		NoOperation,
		"",
		backend.NewCapabilityError("relation_migration", detail, nil),
	)
}

func executeLoadedFencedMigration(
	ctx context.Context,
	session backend.RevisionFencedSession,
	before ProjectState,
	materialized loadedMaterializedStep,
	historyDigest string,
	registry DataRegistry,
) (ProjectState, error) {
	prepared := materialized.prepared
	if err := ctx.Err(); err != nil {
		return before.Clone(), executionContextError(prepared.step, err)
	}
	transitionKind := backend.HistoryTransitionApply
	if prepared.step.Direction == DirectionBackward {
		transitionKind = backend.HistoryTransitionUnapply
	}
	transition := backend.HistoryTransition{
		Migration: backend.AppliedMigration{App: prepared.step.Key.App, Name: prepared.step.Key.Name, HistoryDigest: historyDigest},
		Kind:      transitionKind,
	}

	beginIntent := loadedBackendRelationIntent(materialized.intent)
	if err := ctx.Err(); err != nil {
		return before.Clone(), executionContextError(prepared.step, err)
	}
	transaction, beginErr := session.BeginMigration(ctx, transition, beginIntent)
	if beginErr != nil {
		primary := classifyLifecycleError(beginErr, CategoryTransaction, CodeBeginFailed, prepared.step)
		if !isNilInterface(transaction) {
			return before.Clone(), rollbackFenced(ctx, transaction, primary)
		}
		return before.Clone(), primary
	}
	if isNilInterface(transaction) {
		return before.Clone(), migrationError(
			CategoryTransaction,
			CodeBeginFailed,
			prepared.step.Direction,
			prepared.migration,
			NoOperation,
			"",
			errors.New("backend returned a nil revision-fenced transaction"),
		)
	}
	if err := ctx.Err(); err != nil {
		return before.Clone(), rollbackFenced(ctx, transaction, executionContextError(prepared.step, err))
	}

	if primary := executeLoadedMigrationBody(
		ctx,
		prepared.migration,
		prepared.step.Direction,
		materialized.execution,
		transaction,
		registry,
	); primary != nil {
		return before.Clone(), rollbackFenced(ctx, transaction, primary)
	}

	outcome, commitErr := transaction.CommitFenced(ctx)
	switch outcome.Durability {
	case backend.CommitCommitted:
		committed := before
		if !materialized.stateUnchanged {
			committed = prepared.after
		}
		if commitErr == nil {
			return committed, nil
		}
		return committed, migrationError(
			CategoryTransaction,
			CodeCommitCleanupFailed,
			prepared.step.Direction,
			prepared.migration,
			NoOperation,
			"",
			commitErr,
		)
	case backend.CommitRolledBack:
		if commitErr == nil {
			commitErr = errors.New("backend reported a rolled-back commit without an error")
		}
		return before.Clone(), classifyLifecycleError(commitErr, CategoryTransaction, CodeCommitFailed, prepared.step)
	case backend.CommitUnknown:
		if commitErr == nil {
			commitErr = errors.New("backend reported an unknown commit outcome without an error")
		}
		return before.Clone(), migrationError(
			CategoryTransaction,
			CodeCommitOutcomeUnknown,
			prepared.step.Direction,
			prepared.migration,
			NoOperation,
			"",
			commitErr,
		)
	default:
		if commitErr == nil {
			commitErr = fmt.Errorf("backend returned invalid commit durability %d", outcome.Durability)
		} else {
			commitErr = fmt.Errorf("backend returned invalid commit durability %d: %w", outcome.Durability, commitErr)
		}
		return before.Clone(), migrationError(
			CategoryTransaction,
			CodeCommitOutcomeUnknown,
			prepared.step.Direction,
			prepared.migration,
			NoOperation,
			"",
			commitErr,
		)
	}
}

func loadedBackendRelationIntent(value loadedRelationIntent) backend.MigrationIntent {
	intent := backend.MigrationIntent{
		Operations:   make([]backend.MigrationOperation, len(value.operations)),
		FinalCatalog: migrationgraph.CloneCatalogChanges(value.finalCatalog),
	}
	for operationIndex := range value.operations {
		operation := value.operations[operationIndex]
		targets := make([]backend.MigrationTarget, len(operation.targets))
		for targetIndex := range operation.targets {
			target := operation.targets[targetIndex]
			targets[targetIndex] = backend.MigrationTarget{
				SourceField: target.sourceField.Clone(),
				TargetModel: target.targetModel.Clone(),
				TargetKey:   target.targetKey.Clone(),
			}
		}
		intent.Operations[operationIndex] = backend.MigrationOperation{
			OperationIndex: operation.operationIndex,
			Kind:           backend.MigrationOperationKind(operation.kind),
			Before:         operation.before.Clone(),
			After:          operation.after.Clone(),
			Targets:        targets,
			RelatedModels:  backend.CloneMigrationModels(operation.relatedModels),
			Statements:     migrationsql.Clone(operation.statements),
			SeparatedSQL:   operation.separatedSQL,
		}
	}
	return intent
}

func executeLoadedMigrationBody(
	ctx context.Context,
	migration Migration,
	direction Direction,
	operations []loadedOperationView,
	transaction migrationBodyTransaction,
	registry DataRegistry,
) *Error {
	step := PlanStep{Key: migration.Key(), Direction: direction}
	for _, operation := range operations {
		if err := ctx.Err(); err != nil {
			return executionContextError(step, err)
		}
		from := loadedSparseProjectState(operation.appLabel, operation.before, operation.beforeExists)
		to := loadedSparseProjectState(operation.appLabel, operation.after, operation.afterExists)
		if err := ctx.Err(); err != nil {
			return executionContextError(step, err)
		}
		var err error
		switch op := operation.operation.(type) {
		case RunData:
			err = registry.execute(ctx, transaction, operation.intentIndex, op, direction)
		case RunSQL:
			if tx, ok := transaction.(backend.SQLTransaction); ok {
				err = tx.RunSQL(ctx, operation.intentIndex)
			} else {
				err = backend.NewCapabilityError("run_sql", "transaction cannot execute sealed SQL", nil)
			}
		default:
			if direction == DirectionForward {
				err = op.databaseForward(ctx, transaction, from, to)
			} else {
				err = op.databaseBackward(ctx, transaction, from, to)
			}
		}
		if err != nil {
			category, code := operationErrorClass(err)
			source := migration.Operations[operation.index]
			if _, separated := source.(SeparateDatabaseAndState); separated {
				err = fmt.Errorf("database operation %d (%s): %w", operation.intentIndex, operation.operation.Kind(), err)
			}
			return migrationError(category, code, direction, migration, operation.index, source.Kind(), err)
		}
		if err := ctx.Err(); err != nil {
			return migrationError(
				CategoryExecution,
				CodeOperationFailed,
				direction,
				migration,
				operation.index,
				migration.Operations[operation.index].Kind(),
				err,
			)
		}
	}

	var err error
	if direction == DirectionForward {
		err = transaction.RecordApplied(ctx, migration.App, migration.Name)
	} else {
		err = transaction.RecordUnapplied(ctx, migration.App, migration.Name)
	}
	if err != nil {
		category, code := recorderErrorClass(err)
		return migrationError(category, code, direction, migration, NoOperation, "", err)
	}
	if err := ctx.Err(); err != nil {
		return executionContextError(step, err)
	}
	return nil
}

func relationMigrationUnsupported(definitions []Migration, direction Direction, cause error) *Error {
	migration := Migration{}
	found := false
	for index := range definitions {
		if migrationContainsRelation(definitions[index]) {
			if !found || migrationKeyLess(definitions[index].Key(), migration.Key()) {
				migration = definitions[index]
				found = true
			}
		}
	}
	if !found && len(definitions) != 0 {
		migration = definitions[0]
		for index := 1; index < len(definitions); index++ {
			if migrationKeyLess(definitions[index].Key(), migration.Key()) {
				migration = definitions[index]
			}
		}
	}
	capability := backend.NewCapabilityError("relation_migration", "validated relation lifecycle is unavailable", cause)
	return migrationError(CategoryCapability, CodeUnsupported, direction, migration, NoOperation, "", capability)
}

func definitionsContainRelation(definitions []Migration) bool {
	for index := range definitions {
		if migrationContainsRelation(definitions[index]) {
			return true
		}
	}
	return false
}

func migrationContainsRelation(migration Migration) bool {
	for _, operation := range migration.Operations {
		switch value := operationValue(operation).(type) {
		case AddManyToMany, RemoveManyToMany, RenameManyToMany, AlterManyToMany:
			return true
		case RenameModel:
			if modelContainsRelation(value.Before) || modelContainsRelation(value.After) {
				return true
			}
		case DeleteModel:
			if modelContainsRelation(value.Model) {
				return true
			}
		case CreateModel:
			if modelContainsRelation(value.Model) {
				return true
			}
		case AddField:
			if fieldContainsRelation(value.Field) {
				return true
			}
		case RemoveField:
			if fieldContainsRelation(value.Field) {
				return true
			}
		}
	}
	return false
}

func modelContainsRelation(model ir.Model) bool {
	if len(model.ManyToMany) != 0 {
		return true
	}
	for index := range model.Fields {
		if fieldContainsRelation(model.Fields[index]) {
			return true
		}
	}
	return false
}

func fieldContainsRelation(field ir.Field) bool {
	return field.Kind == ir.FieldForeignKey || field.Relation != nil
}

func inspectLifecycleRequest(request LifecycleRequest) (lifecycleRequestKind, []Target, error) {
	switch request.kind {
	case lifecycleRequestLatest:
		if request.targets != nil {
			return 0, nil, invalidLifecycleRequest()
		}
		return lifecycleRequestLatest, nil, nil
	case lifecycleRequestTargeted:
		if len(request.targets) == 0 {
			return 0, nil, invalidLifecycleRequest()
		}
		return lifecycleRequestTargeted, request.targets, nil
	default:
		return 0, nil, invalidLifecycleRequest()
	}
}

func validateLoadedLifecycleTargets(definitions []Migration, targets []Target) error {
	if len(targets) > maxLoadedDefinitions {
		return invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded lifecycle target count exceeds resource limit"))
	}
	budget := loadedLifecycleIdentityBudget{}
	if err := budget.consumeDefinitions(definitions); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	if err := budget.consumeNodes("targets", len(targets)); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	for index := range targets {
		if err := budget.consumeTarget(index, targets[index]); err != nil {
			return invalidLoadedState(Migration{}, NoOperation, "", err)
		}
	}
	return nil
}

func validateLoadedHistoryPlanResources(
	definitions []Migration,
	targetCount int,
	records []backend.AppliedMigration,
) error {
	if len(records) > maxLoadedDefinitions {
		return invalidLoadedState(Migration{}, NoOperation, "", errors.New("loaded applied-history record count exceeds resource limit"))
	}
	budget := loadedLifecycleIdentityBudget{}
	if err := budget.consumeDefinitions(definitions); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	if err := budget.consumeNodes("targets", targetCount); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	if err := budget.consumeNodes("records", len(records)); err != nil {
		return invalidLoadedState(Migration{}, NoOperation, "", err)
	}
	for index := range records {
		if err := budget.consumeString(fmt.Sprintf("records[%d].app", index), records[index].App); err != nil {
			return invalidLoadedState(Migration{}, NoOperation, "", err)
		}
		if err := budget.consumeString(fmt.Sprintf("records[%d].name", index), records[index].Name); err != nil {
			return invalidLoadedState(Migration{}, NoOperation, "", err)
		}
		if digest := records[index].HistoryDigest; digest != "" {
			if _, err := backend.ParseDefinitionHistoryDigest(digest); err != nil {
				return migrationError(CategoryHistory, CodeHistoryRevisionIntegrity, "", Migration{App: records[index].App, Name: records[index].Name}, NoOperation, "", err)
			}
			if err := budget.consumeString(fmt.Sprintf("records[%d].history_digest", index), digest); err != nil {
				return invalidLoadedState(Migration{}, NoOperation, "", err)
			}
		}
	}
	return nil
}

type loadedLifecycleIdentityBudget struct {
	nodes uint64
	bytes uint64
}

func (budget *loadedLifecycleIdentityBudget) consumeDefinitions(definitions []Migration) error {
	if err := budget.consumeNodes("definitions", len(definitions)); err != nil {
		return err
	}
	for definitionIndex := range definitions {
		definition := definitions[definitionIndex]
		prefix := fmt.Sprintf("definitions[%d]", definitionIndex)
		if err := budget.consumeString(prefix+".app", definition.App); err != nil {
			return err
		}
		if err := budget.consumeString(prefix+".name", definition.Name); err != nil {
			return err
		}
		if err := budget.consumeNodes(prefix+".dependencies", len(definition.Dependencies)); err != nil {
			return err
		}
		for dependencyIndex := range definition.Dependencies {
			dependency := definition.Dependencies[dependencyIndex]
			dependencyPrefix := fmt.Sprintf("%s.dependencies[%d]", prefix, dependencyIndex)
			if err := budget.consumeString(dependencyPrefix+".app", dependency.App); err != nil {
				return err
			}
			if err := budget.consumeString(dependencyPrefix+".name", dependency.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

func (budget *loadedLifecycleIdentityBudget) consumeTarget(index int, target Target) error {
	prefix := fmt.Sprintf("targets[%d]", index)
	switch target.kind {
	case targetNamed:
		if err := budget.consumeString(prefix+".app", target.key.App); err != nil {
			return err
		}
		return budget.consumeString(prefix+".name", target.key.Name)
	case targetZero, targetKnownAppZero:
		return budget.consumeString(prefix+".app", target.app)
	default:
		// Planner owns target-shape errors. Resource validation only bounds
		// caller-controlled traversal before the request is copied.
		return nil
	}
}

func (budget *loadedLifecycleIdentityBudget) consumeNodes(path string, count int) error {
	if count < 0 || uint64(count) > loadedDerivedIntentMaxNodes-budget.nodes {
		return fmt.Errorf("loaded lifecycle %s exceeds aggregate node resource limit", path)
	}
	budget.nodes += uint64(count)
	return nil
}

func (budget *loadedLifecycleIdentityBudget) consumeString(path, value string) error {
	if len(value) > maxLoadedDefinitionBytes {
		return fmt.Errorf("loaded lifecycle identity %s has %d bytes, maximum %d", path, len(value), maxLoadedDefinitionBytes)
	}
	if uint64(len(value)) > uint64(maxLoadedDefinitionSetBytes)-budget.bytes {
		return fmt.Errorf("loaded lifecycle identity bytes exceed aggregate resource limit")
	}
	budget.bytes += uint64(len(value))
	return nil
}

func invalidLifecycleRequest() error {
	return newPlanningError(CategoryPlan, CodeInvalidTarget, MigrationKey{}, MigrationKey{}, nil)
}

func rollbackFenced(ctx context.Context, transaction backend.RevisionFencedTransaction, primary *Error) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lifecycleCleanupTimeout)
	defer cancel()
	if err := transaction.Rollback(cleanupCtx); err != nil {
		primary.RollbackCause = err
	}
	return primary
}

func revisionFenceUnsupportedError(cause error) *Error {
	return migrationError(
		CategoryCapability,
		CodeRevisionFenceUnsupported,
		"",
		Migration{},
		NoOperation,
		"",
		cause,
	)
}

func classifyLifecycleError(err error, fallbackCategory ErrorCategory, fallbackCode ErrorCode, step PlanStep) *Error {
	category, code := fallbackCategory, fallbackCode
	if classifiedCategory, classifiedCode, ok := backendErrorClass(err); ok {
		category, code = classifiedCategory, classifiedCode
	}
	return migrationError(
		category,
		code,
		step.Direction,
		Migration{App: step.Key.App, Name: step.Key.Name},
		NoOperation,
		"",
		err,
	)
}

func revisionFenceErrorClass(err error) (ErrorCategory, ErrorCode, bool) {
	var fenceError *backend.RevisionFenceError
	if !errors.As(err, &fenceError) {
		return "", "", false
	}
	// A typed-nil carrier or an unknown/zero kind is itself malformed fence
	// state. Fail closed as integrity instead of degrading it according to the
	// operation stage that happened to expose it.
	if fenceError == nil {
		return CategoryHistory, CodeHistoryRevisionIntegrity, true
	}
	switch fenceError.Kind {
	case backend.RevisionFenceFailureAdoptionRequired:
		return CategoryCapability, CodeRevisionFenceAdoptionRequired, true
	case backend.RevisionFenceFailureStale:
		return CategoryConflict, CodeStaleHistoryRevision, true
	case backend.RevisionFenceFailureContended:
		return CategoryTransaction, CodeHistoryRevisionContended, true
	case backend.RevisionFenceFailureIntegrity:
		return CategoryHistory, CodeHistoryRevisionIntegrity, true
	default:
		return CategoryHistory, CodeHistoryRevisionIntegrity, true
	}
}
