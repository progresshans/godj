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
				{SQLPosition: 1, ModelChange: ModelChange{a.Model, b.Model}},
				{SQLPosition: 3, ModelChange: ModelChange{b.Model, a.Model}},
				{SQLPosition: 5, ModelChange: ModelChange{a.Model, c.Model}},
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
			func(i *MigrationIntent) { i.FinalCatalog[1].SQLPosition = 1 },
			func(i *MigrationIntent) { i.FinalCatalog[2].SQLPosition = 3 },
		} {
			bad := intent.Clone()
			mutate(&bad)
			if _, err := ResolveMigrationGraphPlan("graph", "renames", false, bad); err == nil {
				t.Fatal("accepted occupied, retired, mismatched or out-of-order model authority", fixed)
			}
		}
	}
}
