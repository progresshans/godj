package migrationgraph

import (
	"testing"

	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/schema/ir"
)

func TestCatalogModelNamesChangeAtTheirAuthoredSQLPosition(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		model := func(name string) MigrationModel {
			m := graphTestModel(t, "graph", name)
			if fixed {
				m.Model.DBTable = "shared_catalog_table"
			}
			return m
		}
		a, b, c := model("a"), model("b"), model("c")
		read := func(m MigrationModel) MigrationOperation {
			return MigrationOperation{Kind: MigrationRunData, RelatedModels: []MigrationModel{m}}
		}
		sql := MigrationOperation{Kind: MigrationRunSQL, SeparatedSQL: true, Statements: []migrationsql.Statement{{SQL: "SELECT 1"}}}
		intent := MigrationIntent{Operations: []MigrationOperation{read(a), sql, read(b), sql, read(a), sql, read(c)},
			FinalCatalog: []CatalogChange{
				{AfterOperation: 1, ModelChange: ModelChange{a.Model, b.Model}},
				{AfterOperation: 3, ModelChange: ModelChange{b.Model, a.Model}},
				{AfterOperation: 5, ModelChange: ModelChange{a.Model, c.Model}},
			},
		}
		for i := range intent.Operations {
			intent.Operations[i].OperationIndex = i
		}
		plan, err := ResolveMigrationGraphPlan("graph", "renames", false, intent)
		if err != nil || len(plan.CatalogPhases()) != 7 || len(plan.InitialModels()) != 1 || len(plan.FinalModels()) != 1 ||
			!plan.InitialModels()[0].Model.Equal(a.Model) || !plan.FinalModels()[0].Model.Equal(c.Model) {
			t.Fatal("historical names or physical boundaries were merged out of order", fixed, err)
		}
		for _, mutate := range []func(*MigrationIntent){
			func(i *MigrationIntent) { i.Operations[0].RelatedModels = []MigrationModel{a, b} },
			func(i *MigrationIntent) { i.Operations[2] = read(a); i.Operations[2].OperationIndex = 2 },
			func(i *MigrationIntent) {
				different := graphTestModel(t, "graph", "b", ir.Field{Name: "extra", GoName: "Extra", Kind: ir.FieldText})
				i.Operations[2].RelatedModels = []MigrationModel{different}
			},
			func(i *MigrationIntent) { i.FinalCatalog[1].AfterOperation = 1 },
			func(i *MigrationIntent) { i.FinalCatalog[2].AfterOperation = 3 },
		} {
			bad := intent.Clone()
			mutate(&bad)
			if _, err := ResolveMigrationGraphPlan("graph", "renames", false, bad); err == nil {
				t.Fatal("accepted occupied, retired, mismatched or out-of-order model authority", fixed)
			}
		}
	}
}

func TestStateOnlyCatalogAliasRequiresAnIdenticalPhysicalTable(t *testing.T) {
	field := ir.Field{Name: "code", GoName: "Code", Kind: ir.FieldText, Nullable: true}
	base := graphTestModel(t, "graph", "entry")
	first := graphTestModel(t, "graph", "entry", field)
	next := graphTestModel(t, "graph", "record", field)
	for _, model := range []*MigrationModel{&base, &first, &next} {
		model.Model.DBTable = "ledger"
	}
	intent := MigrationIntent{Operations: []MigrationOperation{
		{Kind: MigrationAddField, Before: base.Model, After: first.Model},
		{OperationIndex: 1, Kind: MigrationRunData, RelatedModels: []MigrationModel{next}},
	}, FinalCatalog: []CatalogChange{{AfterOperation: 0, StateOnly: true, ModelChange: ModelChange{Before: first.Model, After: next.Model}}}}
	plan, err := ResolveMigrationGraphPlan("graph", "alias", false, intent)
	if err != nil || len(plan.CatalogPhases()) != 2 || len(plan.InitialModels()) != 1 || len(plan.FinalModels()) != 1 ||
		!plan.InitialModels()[0].Model.Equal(base.Model) || !plan.FinalModels()[0].Model.Equal(next.Model) {
		t.Fatal("metadata-only identity at the boundary after a real field addition", err)
	}
	for _, mutate := range []func(*MigrationIntent){
		func(i *MigrationIntent) { i.FinalCatalog[0].StateOnly = false },
		func(i *MigrationIntent) { i.FinalCatalog[0].After.DBTable = "other_table" },
		func(i *MigrationIntent) { i.FinalCatalog[0].After.Fields[1].Column = "other_column" },
		func(i *MigrationIntent) { i.FinalCatalog[0].After.Fields[1].Unique = true },
		func(i *MigrationIntent) { i.FinalCatalog[0].After = ir.Model{} },
		func(i *MigrationIntent) { i.FinalCatalog[0].AfterOperation = 1 },
	} {
		bad := intent.Clone()
		mutate(&bad)
		if _, err := ResolveMigrationGraphPlan("graph", "alias", false, bad); err == nil {
			t.Fatal("a state-only alias changed storage or bypassed its consumer")
		}
	}
}
