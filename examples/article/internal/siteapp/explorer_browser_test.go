//go:build godj_browser

package siteapp

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/progresshans/godj/auth"
	"github.com/progresshans/godj/db/sqlite"
	"github.com/progresshans/godj/examples/article/articleapp"
	"github.com/progresshans/godj/examples/article/internal/accounts"
	"github.com/progresshans/godj/examples/article/internal/accounttest"
	"github.com/progresshans/godj/query"
)

func provisionExplorerReader(t *testing.T, backend *sqlite.Backend, adminPassword, readerPassword string) {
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
	var keys []int64
	for _, permission := range []auth.Permission{"godj.admin.access", articleapp.ArticleViewPermission} {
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
		keys = append(keys, created.ID)
	}
	creator := runtime.Accounts().Creator()
	input, err := creator.Manager().Input(map[string]query.Value{
		"username": query.String("explorer-reader"), "email": query.String(""),
		"active": query.Boolean(true), "staff": query.Boolean(true), "superuser": query.Boolean(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	input, err = input.WithCollections(map[string][]int64{"permissions": keys})
	if err != nil {
		t.Fatal(err)
	}
	prepared, err := creator.Prepare(ctx, bootstrap.Principal(), input, readerPassword)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = creator.Commit(ctx, bootstrap.Principal(), prepared); err != nil {
		t.Fatal(err)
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
	provisionExplorerReader(t, backend, editor, reader)
	site, err := New(t.Context(), NewConfig(backend).WithLoopbackAuthentication())
	if err != nil {
		t.Fatal(err)
	}
	server := newSiteAppTestServer(t, site)
	config, err := json.Marshal(map[string]string{"origin": server.URL, "editor": editor, "reader": reader})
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
	checkExplorerRows(t, t.Context(), openSiteAppCSRFBackend(t, t.Context(), dsn), output)
}

func checkExplorerRows(t *testing.T, ctx context.Context, backend *sqlite.Backend, output string) {
	t.Helper()
	repository, err := articleapp.NewRepository(backend)
	if err != nil {
		t.Fatal(err)
	}
	page, err := repository.List(ctx, articleapp.ListOptions{Limit: 10})
	if err != nil || page.Total != 1 || len(page.Articles) != 1 {
		t.Fatal("unexpected durable Article count", page.Total, err)
	}
	row := page.Articles[0]
	if row.ID <= 0 || row.Title != "Article from API explorer" || !row.Published || row.Summary != nil {
		t.Fatal("the browser's edited Article was not committed")
	}
	receipt, err := json.Marshal(map[string]any{"id": row.ID, "title": row.Title, "published": row.Published, "summary": row.Summary, "total": page.Total})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(output, "native.json"), receipt, 0o600); err != nil {
		t.Fatal(err)
	}
}
