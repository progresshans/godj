// Package sourceaudit cross-checks test-owned attestation inventories against
// the native Go toolchain's actual local dependencies and embedded assets.
// It is used by conformance tests, never by a product request or capture loader.
package sourceaudit

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/progresshans/godj/internal/gobuild"
	"github.com/progresshans/godj/internal/testenv"
)

// RequireDependencies does not derive an expected inventory from the owner's
// own lists. Go independently reports files selected for the current build
// mode, including native sources and go:embed assets. Every local dependency
// must be hashed and its containing path protected from symlink substitution.
func RequireDependencies(t *testing.T, maxFiles int, owned, protected func(string) bool, targets ...string) {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("locate source audit repository")
		}
		root = parent
	}
	module, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.Contains(string(module), "module github.com/progresshans/godj\n") {
		t.Fatal("source audit root is not GoDj")
	}
	// Print only local dependency file paths. %q provides an unambiguous frame
	// across host paths containing whitespace; no file contents are emitted.
	template := `{{if and .Module (eq .Module.Path "github.com/progresshans/godj")}}{{range .GoFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .CgoFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .EmbedFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .CFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .HFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .SFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{range .SysoFiles}}{{printf "%q\n" (printf "%s/%s" $.Dir .)}}{{end}}{{end}}`
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "go", append([]string{"list", "-deps", "-f", template}, targets...)...)
	command.Dir = root
	command.Env = testenv.OfflineGo(os.Environ(), dependencyFlags)
	command.WaitDelay = 5 * time.Second
	var diagnostic gobuild.Capture
	command.Stderr = &diagnostic
	stdout, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	files, readErr := nativeFiles(stdout, root, maxFiles)
	if readErr != nil {
		cancel()
		stdout.Close()
	}
	waitErr := command.Wait()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if waitErr != nil {
		t.Fatalf("native dependency discovery failed: %v: %s", waitErr, gobuild.Summary(nil, diagnostic.Bytes(), command.Env))
	}
	if diagnostic.Len() != 0 {
		t.Fatalf("native dependency discovery emitted diagnostics: %s", gobuild.Summary(nil, diagnostic.Bytes(), command.Env))
	}
	if len(files) == 0 {
		t.Fatal("native dependency discovery was empty")
	}
	for _, relative := range slices.Sorted(maps.Keys(files)) {
		if !owned(relative) {
			t.Error("unbound native dependency", relative)
		}
		directory := filepath.ToSlash(filepath.Dir(relative))
		if !protected(directory) {
			t.Error("dependency directory can hide behind a symlink", directory)
		}
	}
}

// go list emits a quoted absolute path per line. A checkout prefix can repeat
// thousands of times. Bound each frame and the owner's unique file count.
func nativeFiles(output io.Reader, root string, maxFiles int) (map[string]struct{}, error) {
	const maxFrame = 128 << 10
	reader := bufio.NewReaderSize(output, maxFrame)
	files := make(map[string]struct{})
	for {
		frame, err := reader.ReadSlice('\n')
		if err == io.EOF && len(frame) == 0 {
			return files, nil
		}
		if err != nil {
			return nil, fmt.Errorf("incomplete native dependency record: %w", err)
		}
		if len(frame) == 1 {
			continue
		}
		absolute, err := strconv.Unquote(string(frame[:len(frame)-1]))
		if err != nil || !filepath.IsAbs(absolute) {
			return nil, errors.New("invalid absolute native dependency record")
		}
		relative, err := filepath.Rel(root, absolute)
		if err != nil || !filepath.IsLocal(relative) || relative == "." {
			return nil, errors.New("native dependency escaped repository or named the root")
		}
		relative = filepath.ToSlash(relative)
		if _, exists := files[relative]; exists {
			continue // One file may also be selected by go:embed.
		}
		if len(files) >= maxFiles {
			return nil, fmt.Errorf("native dependencies exceed the owner's limit of %d files", maxFiles)
		}
		files[strings.Clone(relative)] = struct{}{}
	}
}
