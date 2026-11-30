package backend

import (
	"context"
	"database/sql"
	"errors"
	"github.com/progresshans/godj/query"
	"reflect"
	"testing"
)

func TestMigrationSQLRendererCurrentPublicShape(t *testing.T) {
	t.Parallel()

	request := reflect.TypeOf(MigrationSQLRequest{})
	wantFields := []struct {
		name   string
		typeOf reflect.Type
	}{
		{name: "App", typeOf: reflect.TypeOf("")},
		{name: "Name", typeOf: reflect.TypeOf("")},
		{name: "Backwards", typeOf: reflect.TypeOf(false)},
		{name: "Intent", typeOf: reflect.TypeOf(MigrationIntent{})},
	}
	if request.NumField() != len(wantFields) {
		t.Fatalf("MigrationSQLRequest fields = %d, want %d", request.NumField(), len(wantFields))
	}
	for index, want := range wantFields {
		field := request.Field(index)
		if field.Name != want.name || field.Type != want.typeOf {
			t.Fatalf("request field[%d] = %s %s, want %s %s", index, field.Name, field.Type, want.name, want.typeOf)
		}
	}

	renderer := reflect.TypeOf((*MigrationSQLRenderer)(nil)).Elem()
	method, ok := renderer.MethodByName("RenderMigrationSQL")
	wantMethod := reflect.TypeOf((func(context.Context, MigrationSQLRequest) ([][]string, error))(nil))
	if !ok || method.Type != wantMethod || renderer.NumMethod() != 1 {
		t.Fatalf("MigrationSQLRenderer method = %#v, want %s", method, wantMethod)
	}
}

type cancelAfterStatement struct {
	cancel context.CancelFunc
	calls  int
}

func (db *cancelAfterStatement) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	db.calls++
	db.cancel()
	return nil, nil
}

func TestSQLGroupHonorsCancellationBetweenStatements(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	db := &cancelAfterStatement{cancel: cancel}
	err := ExecuteSQL(ctx, db, []SQLStatement{{SQL: "SELECT 1"}, {SQL: "SELECT 2"}}, "main", func(int) string { return "?" }, query.Value.DatabaseValue)
	if !errors.Is(err, context.Canceled) || db.calls != 1 {
		t.Fatalf("executed %d statements: %v", db.calls, err)
	}
}
