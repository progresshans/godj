//go:build darwin || linux

package projectcheck

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestMessageCatalogDirectoryPublication(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "screen.go")
	content := []byte("package site\nimport l \"github.com/progresshans/godj/i18n\"\nfunc title(m l.Messages)string{return l.Gettext(m,\"Old desk\")}\n")
	if err := os.WriteFile(source, content, 0o644); err != nil {
		t.Fatal(err)
	}
	var out, diag bytes.Buffer
	invoke := func(ctx context.Context, flags ...string) int {
		t.Helper()
		out.Reset()
		diag.Reset()
		return RunMessages(ctx, root, append([]string{"makemessages", "--domain", "library"}, flags...), &out, &diag, nil)
	}
	if invoke(t.Context(), "--check") == 0 {
		t.Fatal("absent template reported current")
	}
	if _, err := os.Stat(filepath.Join(root, "locale")); !os.IsNotExist(err) {
		t.Fatal("check created a directory", err)
	}
	if invoke(t.Context()) != 0 || out.String() != "locale/library.pot\n" {
		t.Fatal(diag.String(), out.String())
	}
	target := filepath.Join(root, "locale", "library.pot")
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := os.Open(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, bytes.ReplaceAll(content, []byte("Old desk"), []byte("New desk")), 0o644); err != nil {
		t.Fatal(err)
	}
	if invoke(t.Context()) == 0 || !strings.Contains(diag.String(), "busy") {
		t.Fatal("concurrent catalog publication accepted", diag.String())
	}
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if invoke(ctx) == 0 {
		t.Fatal("cancelled publication accepted")
	}
	still, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(before, still) {
		t.Fatal("previous catalog changed after failure", err)
	}
	if invoke(t.Context()) != 0 || invoke(t.Context(), "--check") != 0 {
		t.Fatal(diag.String())
	}
	after, err := os.ReadFile(target)
	if err != nil || !bytes.Contains(after, []byte(`msgid "New desk"`)) {
		t.Fatal("retry missed new source", err)
	}
}
