package backend

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/progresshans/godj/schema/ir"
)

func TestStateOnlyCatalogAliasRequiresBoundHistory(t *testing.T) {
	intent := MigrationIntent{
		Operations:   []MigrationOperation{{Kind: MigrationAddField}, {OperationIndex: 1, Kind: MigrationAddField}},
		FinalCatalog: []CatalogChange{{AfterOperation: 0, StateOnly: true}},
	}
	for _, direction := range []HistoryTransitionKind{HistoryTransitionApply, HistoryTransitionUnapply} {
		transition := HistoryTransition{Kind: direction, Migration: AppliedMigration{App: "test", Name: "rename"}}
		if err := ValidateRequiredHistory(intent, transition); err == nil {
			t.Fatal("alias was authorized without a definition digest", direction)
		}
		transition.Migration.HistoryDigest = "sha256:" + strings.Repeat("ab", 32)
		if err := ValidateRequiredHistory(intent, transition); err != nil {
			t.Fatal(direction, err)
		}
	}
}

func TestMigrationCapabilitiesAndIntentCurrentShape(t *testing.T) {
	capabilities := reflect.TypeOf(MigrationCapabilities{})
	wantCapabilities := []string{
		"CreateModelForeignKeys",
		"AddNullableForeignKey",
		"AddRequiredForeignKeyToEmptyTable",
		"RemoveForeignKey",
		"AlterFieldChoices",
		"AlterFieldStringSemantics",
		"AlterFieldBlank",
		"AlterFieldInputPolicy",
		"AlterFieldDecimalPrecision",
		"AlterFieldRelation",
		"AlterFieldNullability",
		"DefinitionHistory",
		"HistoricalData",
		"RunSQL",
		"CatalogCheckpoints",
		"RenameField",
		"DeleteModel",
		"RenameModel",
		"UniqueConstraints",
		"ColumnIndexes",
		"ExplicitManyToMany",
		"AutomaticManyToMany",
	}
	for _, name := range wantCapabilities {
		field, exists := capabilities.FieldByName(name)
		if !exists || field.Type.Kind() != reflect.Bool {
			t.Fatalf("migration capability %s must be a boolean", name)
		}
	}

	operation := reflect.TypeOf(MigrationOperation{})
	wantOperation := []reflect.Type{
		reflect.TypeOf(int(0)),
		reflect.TypeOf(MigrationOperationKind(0)),
		reflect.TypeOf(ir.Model{}),
		reflect.TypeOf(ir.Model{}),
		reflect.TypeOf([]MigrationTarget(nil)),
		reflect.TypeOf([]MigrationModel(nil)),
		reflect.TypeOf([]SQLStatement(nil)),
		reflect.TypeOf(false),
	}
	if operation.NumField() != len(wantOperation) {
		t.Fatalf("MigrationOperation fields = %d", operation.NumField())
	}
	for index, want := range wantOperation {
		if operation.Field(index).Type != want {
			t.Fatalf("MigrationOperation field[%d] = %s, want %s", index, operation.Field(index).Type, want)
		}
	}
	if MigrationCreateModel != 1 || MigrationDeleteModel != 2 || MigrationAddField != 3 || MigrationRemoveField != 4 || MigrationAlterField != 5 {
		t.Fatalf("migration operation values = %d/%d/%d/%d/%d", MigrationCreateModel, MigrationDeleteModel, MigrationAddField, MigrationRemoveField, MigrationAlterField)
	}
}

func TestMigrationIntentClonePreservesShapeAndDetachesNestedIR(t *testing.T) {
	field := ir.Field{Name: "owner", Default: &ir.Scalar{Kind: ir.ScalarString, String: "before"}, Relation: &ir.ForeignKeyRelation{Target: ir.ModelIdentity{AppLabel: "owners", ModelName: "owner"}}}
	field.Choices = []ir.Choice{{Value: ir.Scalar{Kind: ir.ScalarString, String: "before"}, Label: "Before"}}
	model := ir.Model{Name: "entry", Fields: []ir.Field{field}}
	intent := MigrationIntent{Operations: []MigrationOperation{{
		Before: model, After: model,
		Targets:       []MigrationTarget{{SourceField: field, TargetModel: model, TargetKey: field}},
		RelatedModels: []MigrationModel{{AppLabel: "owners", Model: model}},
	}}}
	cloned := intent.Clone()
	cloned.Operations[0].Before.Fields[0].Default.String = "changed before"
	cloned.Operations[0].After.Fields[0].Relation.Target.AppLabel = "changed after"
	cloned.Operations[0].Targets[0].SourceField.Default.String = "changed source"
	cloned.Operations[0].Targets[0].TargetModel.Fields[0].Default.String = "changed model"
	cloned.Operations[0].Targets[0].TargetKey.Relation.Target.ModelName = "changed key"
	cloned.Operations[0].Before.Fields[0].Choices[0].Label = "changed label"
	cloned.Operations[0].RelatedModels[0].Model.Fields[0].Default.String = "changed transitive default"
	cloned.Operations[0].RelatedModels[0].Model.Fields[0].Relation.Target.ModelName = "changed transitive relation"
	cloned.Operations[0].Targets[0].TargetModel.Fields[0].Choices[0].Value.String = "changed choice"
	if !reflect.DeepEqual(intent.Operations[0].Before, model) || field.Default.String != "before" || field.Choices[0].Label != "Before" || field.Choices[0].Value.String != "before" || field.Relation.Target != (ir.ModelIdentity{AppLabel: "owners", ModelName: "owner"}) {
		t.Fatal("intent clone retained a nested caller alias")
	}
	for _, value := range []MigrationIntent{
		{}, {Operations: []MigrationOperation{}},
		{Operations: []MigrationOperation{{Before: ir.Model{Fields: []ir.Field{}}, Targets: []MigrationTarget{}, RelatedModels: []MigrationModel{}}}},
		{Operations: []MigrationOperation{{Targets: []MigrationTarget{{TargetModel: ir.Model{Fields: []ir.Field{}}}}}}},
	} {
		if !reflect.DeepEqual(value.Clone(), value) {
			t.Fatalf("intent clone changed nil/empty shape: %#v", value)
		}
	}
}

func TestRevisionFencedPortsExposeOneCapabilityAndBeginPath(t *testing.T) {
	backendType := reflect.TypeOf((*RevisionFencedBackend)(nil)).Elem()
	if backendType.NumMethod() != 2 {
		t.Fatalf("RevisionFencedBackend methods = %d, want 2", backendType.NumMethod())
	}
	if method, ok := backendType.MethodByName("MigrationCapabilities"); !ok || method.Type != reflect.TypeOf((func() MigrationCapabilities)(nil)) {
		t.Fatalf("MigrationCapabilities method = %#v", method)
	}

	sessionType := reflect.TypeOf((*RevisionFencedSession)(nil)).Elem()
	begin, ok := sessionType.MethodByName("BeginMigration")
	wantBegin := reflect.TypeOf((func(context.Context, HistoryTransition, MigrationIntent) (RevisionFencedTransaction, error))(nil))
	if !ok || begin.Type != wantBegin {
		t.Fatalf("BeginMigration method = %#v, want %s", begin, wantBegin)
	}
	if _, exists := sessionType.MethodByName("BeginFencedMigration"); exists {
		t.Fatal("legacy scalar begin entry remains public")
	}
	if _, exists := sessionType.MethodByName("BeginRelationFencedMigration"); exists {
		t.Fatal("relation-only begin entry remains public")
	}
}

type migrationPortFixture struct{}

func (*migrationPortFixture) BeginMigration(context.Context) (Transaction, error) { return nil, nil }
func (*migrationPortFixture) MigrationCapabilities() MigrationCapabilities {
	return MigrationCapabilities{}
}
func (*migrationPortFixture) OpenRevisionFencedSession(context.Context) (RevisionFencedSession, error) {
	return &migrationSessionFixture{}, nil
}

type migrationSessionFixture struct{}

func (*migrationSessionFixture) ReadAppliedMigrations(context.Context) ([]AppliedMigration, error) {
	return nil, nil
}
func (*migrationSessionFixture) BeginMigration(context.Context, HistoryTransition, MigrationIntent) (RevisionFencedTransaction, error) {
	return nil, nil
}
func (*migrationSessionFixture) Close(context.Context) error { return nil }

var _ AtomicBackend = (*migrationPortFixture)(nil)
var _ RevisionFencedBackend = (*migrationPortFixture)(nil)
var _ RevisionFencedSession = (*migrationSessionFixture)(nil)
