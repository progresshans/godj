package consumer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/godj-project-bundle/records"
	"github.com/jackc/pgx/v5"
	"github.com/progresshans/godj/db"
	"github.com/progresshans/godj/db/postgres"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/migrations"
	migrationbackend "github.com/progresshans/godj/migrations/backend"
	"github.com/progresshans/godj/migrations/definition"
	"github.com/progresshans/godj/query"
)

type relatedBackend interface {
	db.Session
	db.Atomic
	db.QueryUpdater
	migrationbackend.RevisionFencedBackend
	Close() error
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type relatedPhysicalWriter func(table, column, expression string, id int64) error

type relatedReopen func(context.Context) (relatedBackend, error)

func withRelatedBackends(t *testing.T, run func(*testing.T, relatedBackend, string, relatedPhysicalWriter, relatedReopen)) {
	t.Run("sqlite", func(t *testing.T) {
		url := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "related.db"))
		backend, err := sqlite.Open(t.Context(), url)
		check(t, err)
		t.Cleanup(func() { check(t, backend.Close()) })
		migrateRelated(t, backend)
		run(t, backend, "sqlite", func(table, column, expression string, id int64) error {
			_, err := backend.ExecContext(t.Context(), `UPDATE main.`+pgx.Identifier{"gdj_related_" + table}.Sanitize()+` SET `+pgx.Identifier{column}.Sanitize()+` = `+expression+` WHERE id = ?`, id)
			return err
		}, func(ctx context.Context) (relatedBackend, error) { return sqlite.Open(ctx, url) })
	})
	url := strings.TrimSpace(os.Getenv("GODJ_TEST_POSTGRES_URL"))
	if url == "" {
		if os.Getenv("GODJ_REQUIRE_POSTGRES") == "1" {
			t.Fatal("required PostgreSQL absent")
		}
		return
	}
	t.Run("postgres", func(t *testing.T) {
		connection, err := pgx.Connect(t.Context(), url)
		check(t, err)
		schema := fmt.Sprintf("godj_related_%d_%d", os.Getpid(), time.Now().UnixNano())
		quoted := pgx.Identifier{schema}.Sanitize()
		_, err = connection.Exec(t.Context(), "CREATE SCHEMA "+quoted)
		check(t, err)
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			_, err := connection.Exec(ctx, "DROP SCHEMA "+quoted+" CASCADE")
			check(t, err)
			check(t, connection.Close(ctx))
		})
		config := postgres.Config{URL: url, Schema: schema}
		backend, err := postgres.Open(t.Context(), config)
		check(t, err)
		t.Cleanup(func() { check(t, backend.Close()) })
		migrateRelated(t, backend)
		run(t, backend, "postgres", func(table, column, expression string, id int64) error {
			_, err := connection.Exec(t.Context(), `UPDATE `+quoted+`.`+pgx.Identifier{"gdj_related_" + table}.Sanitize()+` SET `+pgx.Identifier{column}.Sanitize()+` = `+expression+` WHERE id = $1`, id)
			return err
		}, func(ctx context.Context) (relatedBackend, error) { return postgres.Open(ctx, config) })
	})
}

func migrateRelated(t *testing.T, backend relatedBackend) {
	t.Helper()
	migration := migrations.Migration{App: "records", Name: "0001_initial"}
	for _, name := range []string{"group", "datum", "measure", "detail"} {
		found := false
		for _, model := range records.GoDjRelationSchema().Models {
			if model.Name == name {
				migration.Operations = append(migration.Operations, migrations.CreateModel{AppLabel: "records", Model: model})
				found = true
				break
			}
		}
		if !found {
			t.Fatal("missing related generated model", name)
		}
	}
	wire, err := definition.Encode(definition.Producer{Name: "related-consumer", Version: "1"}, migration)
	check(t, err)
	loaded, _, err := definition.Load(definition.Source{SourceID: "related", Document: wire})
	check(t, err)
	_, err = (migrations.Executor{Backend: backend}).Migrate(t.Context(), loaded, migrations.LatestLifecycleRequest())
	check(t, err)
}

type relatedProbe struct {
	relatedBackend
	plans []query.Plan
}

func (p *relatedProbe) Query(ctx context.Context, plan query.Plan) (db.Rows, error) {
	p.plans = append(p.plans, plan)
	return p.relatedBackend.Query(ctx, plan)
}
