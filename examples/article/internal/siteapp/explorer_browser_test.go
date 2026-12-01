//go:build godj_browser

package siteapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/progresshans/godj/api"
	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/examples/article/articleapp"
	"github.com/progresshans/godj/examples/article/internal/accounts"
	"github.com/progresshans/godj/examples/article/internal/accounttest"
	"github.com/progresshans/godj/identity"
	identitymodels "github.com/progresshans/godj/identity/models"
	"github.com/progresshans/godj/query"
)

func provisionExplorerReaders(t *testing.T, backend *sqlite.Backend, adminPassword, articlePassword, groupPassword string) {
	t.Helper()
	ctx := t.Context()
	runtime, err := accounts.New(ctx, backend)
	if err != nil {
		t.Fatal(err)
	}
	bootstrap, err := runtime.Authenticator().Authenticate(ctx, "explorer-editor", adminPassword)
	if err != nil {
		t.Fatal(err)
	}
	catalog := runtime.Catalog().Permissions()
	const adminAccess auth.Permission = "godj.admin.access"
	keys := make(map[auth.Permission]int64)
	for _, permission := range []auth.Permission{adminAccess, articleapp.ArticleViewPermission, identity.ViewGroup} {
		input, err := catalog.Manager().Input(map[string]query.Value{
			"code": query.String(string(permission)), "name": query.String(string(permission)),
		})
		if err != nil {
			t.Fatal(err)
		}
		created, err := catalog.Create(ctx, bootstrap.Principal(), input)
		if err != nil {
			t.Fatal(err)
		}
		keys[permission] = created.ID
	}
	creator := runtime.Accounts().Creator()
	for _, reader := range []struct {
		name, password string
		view           auth.Permission
	}{
		{"explorer-reader", articlePassword, articleapp.ArticleViewPermission},
		{"explorer-group-reader", groupPassword, identity.ViewGroup},
	} {
		input, err := creator.Manager().Input(map[string]query.Value{
			"username": query.String(reader.name), "email": query.String(""),
			"active": query.Boolean(true), "staff": query.Boolean(true), "superuser": query.Boolean(false),
		})
		if err != nil {
			t.Fatal(err)
		}
		input, err = input.WithCollections(map[string][]int64{"permissions": {keys[adminAccess], keys[reader.view]}})
		if err != nil {
			t.Fatal(err)
		}
		prepared, err := creator.Prepare(ctx, bootstrap.Principal(), input, reader.password)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = creator.Commit(ctx, bootstrap.Principal(), prepared); err != nil {
			t.Fatal(err)
		}
	}
}

// The browser owner explicitly enables this test after installing locked
// Chromium. No regular package test needs a browser or reports a placeholder.
func TestArticleExplorerInChromium(t *testing.T) {
	tools, output := os.Getenv("GODJ_BROWSER_TOOLS"), os.Getenv("GODJ_BROWSER_EVIDENCE")
	if tools == "" || !filepath.IsAbs(output) {
		t.Fatal("browser tools and an absolute evidence directory are required")
	}
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "explorer.sqlite3")) + "?mode=rwc&_busy_timeout=5000"
	backend := openSiteAppCSRFBackend(t, t.Context(), dsn)
	migrateSiteAppCSRFSchema(t, t.Context(), backend)
	editor, reader := "Editor-"+rand.Text()+"!4", "Reader-"+rand.Text()+"!5"
	if _, err := accounttest.Provision(t.Context(), backend, "explorer-editor", editor); err != nil {
		t.Fatal(err)
	}
	groupReader := "Group-" + rand.Text() + "!6"
	provisionExplorerReaders(t, backend, editor, reader, groupReader)
	const largeRevision int64 = 1<<53 + 1
	group, err := identitymodels.GroupObjects.Create(t.Context(), backend,
		identitymodels.NewGroupCreate("Browser revision draft").WithRevision(largeRevision))
	if err != nil {
		t.Fatal(err)
	}
	explorerGroup, err := identitymodels.GroupObjects.Create(t.Context(), backend,
		identitymodels.NewGroupCreate("Explorer revision draft").WithRevision(largeRevision))
	if err != nil {
		t.Fatal(err)
	}
	quota, err := api.NewAccountThrottle(api.AccountThrottleConfig{
		Requests: 6, Period: time.Minute, MaxEntries: 24, Clock: func() time.Time { return time.Unix(100, 0) },
	})
	if err != nil {
		t.Fatal(err)
	}
	site, err := New(t.Context(), NewConfig(backend).WithLoopbackAuthentication().WithArticleCreationThrottle(quota))
	if err != nil {
		t.Fatal(err)
	}
	assets := t.TempDir()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /__article_client/index.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; connect-src 'self'")
		_, _ = fmt.Fprint(w, `<!doctype html><title>Independent Article client</title><script src="consumer.js"></script>`)
	})
	mux.HandleFunc("GET /__article_client/consumer.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFile(w, r, filepath.Join(assets, "consumer.js"))
	})
	mux.Handle("/", site)
	server := newSiteAppTestServer(t, mux)
	config, err := json.Marshal(map[string]string{"origin": server.URL, "editor": editor, "reader": reader, "group_reader": groupReader, "assets": assets})
	if err != nil {
		t.Fatal(err)
	}
	root := siteAppRepositoryRoot(t)
	command := exec.CommandContext(t.Context(), "python3", "-B", filepath.Join(root, "scripts/ci/article_browser.py"), "run", "--tools", tools, "--output", output)
	command.Dir, command.Stdin = root, bytes.NewReader(config)
	if text, err := command.CombinedOutput(); err != nil {
		t.Fatalf("Chromium: %v\n%s", err, text)
	}

	// Read the database again through an independent connection after the HTTP
	// requests. A rendered success result alone cannot prove a committed write.
	checkExplorerRows(t, t.Context(), openSiteAppCSRFBackend(t, t.Context(), dsn), output, group, explorerGroup)
}

func checkExplorerRows(t *testing.T, ctx context.Context, backend *sqlite.Backend, output string, sdkGroup, explorerGroup identitymodels.Group) {
	t.Helper()
	repository, err := articleapp.NewRepository(backend)
	if err != nil {
		t.Fatal(err)
	}
	page, err := repository.List(ctx, articleapp.ListOptions{Limit: 10})
	if err != nil || page.Total != 3 || len(page.Articles) != 3 {
		t.Fatal("unexpected durable Article count", page.Total, err)
	}
	rows := make(map[string]int64)
	for _, row := range page.Articles {
		published := row.Title == "Article from API explorer"
		if row.ID <= 0 || row.Summary != nil || row.Published != published ||
			(!published && row.Title != "Version one from explorer" && row.Title != "Version two from installed client") {
			t.Fatal("the browser or installed client committed an unexpected Article")
		}
		rows[row.Title] = row.ID
	}
	if len(rows) != 3 {
		t.Fatal("durable titles are duplicated")
	}
	receipt, err := json.Marshal(map[string]any{"rows": rows, "total": page.Total,
		"group":          checkEditedGroup(t, ctx, backend, sdkGroup, "Browser revision saved"),
		"explorer_group": checkEditedGroup(t, ctx, backend, explorerGroup, "Explorer revision saved")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "native.json"), receipt, 0o600); err != nil {
		t.Fatal(err)
	}
}

func checkEditedGroup(t *testing.T, ctx context.Context, backend *sqlite.Backend, original identitymodels.Group, wantName string) map[string]any {
	t.Helper()
	group, found, err := identitymodels.GroupObjects.Using(backend).Filter(identitymodels.GroupFields.ID.Exact(original.ID)).
		OrderBy(identitymodels.GroupFields.ID.Asc()).First(ctx)
	if err != nil || !found || group.Name != wantName || group.Revision != original.Revision+1 {
		t.Fatal("reopened group does not contain the confirmed edit", wantName, err)
	}
	return map[string]any{"id": group.ID, "name": group.Name, "original": original.Revision, "saved": group.Revision}
}
