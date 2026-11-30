package migrationgraph

import (
	"slices"
	"strings"
	"testing"

	"github.com/progresshans/godj/internal/migrationsql"
	"github.com/progresshans/godj/schema"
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

func TestCatalogRenameKeepsIncomingKeysAcrossAsymmetricScopes(t *testing.T) {
	const app = "library"
	for _, fixed := range []bool{false, true} {
		history := func(name, goName string) (owner, link, tag MigrationModel) {
			t.Helper()
			model := schema.Model{Name: name, GoName: goName, ManyToMany: []schema.ManyToManyField{
				schema.ManyToMany("labels", "Labels", schema.Target(app, "tag"), schema.RelatedName("books")),
			}}
			if fixed {
				model.DBTable = "ledger"
			}
			s, err := schema.Build(schema.Definition{AppLabel: app, Models: []schema.Model{model, {Name: "tag", GoName: "Tag"}}})
			if err != nil {
				t.Fatal(err)
			}
			owner = MigrationModel{app, s.Models[0]}
			storage, err := ir.AutomaticThroughModel(app, owner.Model, owner.Model.ManyToMany[0])
			if err != nil {
				t.Fatal(err)
			}
			return owner, MigrationModel{app, storage}, MigrationModel{app, s.Models[1]}
		}
		old, oldLink, tag := history("entry", "Entry")
		next, newLink, _ := history("record", "Record")
		read := func(owner, link MigrationModel, peer bool) MigrationOperation {
			scope := []MigrationModel{owner, link, tag}
			if peer {
				scope = append(scope, graphTestModel(t, "shelf", "box",
					graphTestFK("root", app, owner.Model.Name), graphTestFK("link", app, link.Model.Name)))
			}
			return MigrationOperation{Kind: MigrationRunData, RelatedModels: scope}
		}
		for _, peerBefore := range []bool{false, true} {
			ops := []MigrationOperation{read(old, oldLink, peerBefore)}
			if !fixed {
				ops = append(ops, MigrationOperation{Kind: MigrationRunSQL, SeparatedSQL: true, Statements: []migrationsql.Statement{{SQL: "SELECT 1"}}})
			}
			move := CatalogChange{AfterOperation: len(ops) - 1, StateOnly: fixed, ModelChange: ModelChange{old.Model, next.Model}}
			ops = append(ops, read(next, newLink, !peerBefore))
			for i := range ops {
				ops[i].OperationIndex = i
			}
			plan, err := ResolveMigrationGraphPlan(app, "rename", false, MigrationIntent{Operations: ops, FinalCatalog: []CatalogChange{move}})
			if err != nil {
				t.Fatal(fixed, peerBefore, err)
			}
			check := func(boundary []MigrationModel, owner, link MigrationModel) {
				t.Helper()
				i := slices.IndexFunc(boundary, func(m MigrationModel) bool { return m.AppLabel == "shelf" && m.Model.Name == "box" })
				if i < 0 || boundary[i].Model.Fields[1].Relation.Target != owner.Identity() || boundary[i].Model.Fields[2].Relation.Target != link.Identity() {
					t.Fatal("lost incoming relation to the root or its automatic through table", fixed, peerBefore, owner.Identity())
				}
			}
			check(plan.InitialModels(), old, oldLink)
			check(plan.FinalModels(), next, newLink)
		}
	}
}

func TestCatalogRenameReservesIncomingNamesBetweenObservations(t *testing.T) {
	old, next := graphTestModel(t, "root", "entry"), graphTestModel(t, "root", "record")
	read := func(root MigrationModel, withPeer bool) MigrationOperation {
		scope := []MigrationModel{root}
		if withPeer {
			fk := graphTestFK("item", "root", root.Model.Name)
			fk.Relation.Reverse = ir.ReverseRelation{Name: "boxes"}
			scope = append(scope, graphTestModel(t, "shelf", "box", fk))
		}
		return MigrationOperation{Kind: MigrationRunData, RelatedModels: scope}
	}
	split := MigrationOperation{Kind: MigrationRunSQL, SeparatedSQL: true, Statements: []migrationsql.Statement{{SQL: "SELECT 1"}}}
	for _, peerBefore := range []bool{false, true} {
		for _, name := range []string{"notes", "boxes"} {
			root := old
			if peerBefore {
				root = next
			}
			withField := graphTestModel(t, "root", root.Model.Name, ir.Field{Name: name, GoName: "Extra", Kind: ir.FieldText, Nullable: true})
			temporary := []MigrationOperation{
				{Kind: MigrationAddField, Before: root.Model, After: withField.Model},
				{Kind: MigrationRemoveField, Before: withField.Model, After: root.Model},
			}
			ops := []MigrationOperation{read(old, peerBefore)}
			if !peerBefore {
				ops = append(ops, temporary...)
			}
			change := CatalogChange{AfterOperation: len(ops), ModelChange: ModelChange{old.Model, next.Model}}
			ops = append(ops, split)
			if peerBefore {
				ops = append(ops, temporary...)
			}
			ops = append(ops, read(next, !peerBefore))
			for i := range ops {
				ops[i].OperationIndex = i
			}
			_, err := ResolveMigrationGraphPlan("root", "rename", false, MigrationIntent{Operations: ops, FinalCatalog: []CatalogChange{change}})
			if name == "notes" && err != nil || name == "boxes" && (err == nil || !strings.Contains(err.Error(), "reverse name")) {
				t.Fatal("transient field conflicts with an incoming name outside this operation's scope", peerBefore, name, err)
			}
		}
	}
}
