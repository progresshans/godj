package projectgenerate

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/progresshans/godj/internal/gobuild"
	"golang.org/x/mod/sumdb/dirhash"
)

func TestCandidateWorkspaceSeedsOnlyVerifiedCompileInputs(t *testing.T) {
	const mod, version = "example.com/large", "v1.0.0"
	const relative = mod + "@" + version + "/testdata/table"
	host, project := t.TempDir(), t.TempDir()
	t.Setenv("GOMODCACHE", host)
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv(gobuild.ColdBuildEnvironment, "")
	writeProjectGenerateTestFile(t, project, "go.mod", []byte("module example.com/site\n\ngo 1.26.0\n\nrequire "+mod+" "+version+"\n"), 0600)
	data := bytes.Repeat([]byte("A"), 4<<20)
	writeProjectGenerateTestFile(t, host, relative, data, 0444)
	archive := "cache/download/" + mod + "/@v/" + version + ".zip"
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	member, err := zw.CreateHeader(&zip.FileHeader{Name: relative, Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := member.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	writeProjectGenerateTestFile(t, host, archive, buf.Bytes(), 0444)
	sum, err := dirhash.HashZip(filepath.Join(host, archive), dirhash.Hash1)
	if err != nil {
		t.Fatal(err)
	}
	writeProjectGenerateTestFile(t, project, "go.sum", []byte(mod+" "+version+" "+sum+"\n"), 0600)
	root, err := captureProjectRoot(project)
	if err != nil {
		t.Fatal(err)
	}
	workspace, err := createCandidateWorkspace(t.Context(), root.absolute)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(workspace.root); err != nil {
			t.Error(err)
		}
	})
	cache := filepath.Join(workspace.root, "gomodcache")
	empty := func() {
		t.Helper()
		if entries, err := os.ReadDir(cache); err != nil || len(entries) != 0 {
			t.Fatal("module files prepared outside candidate compilation", entries, err)
		}
	}
	empty() // External namespace inspection also uses this constructor.
	replaced := root
	replaced.inode++
	if err := workspace.seedModules(t.Context(), replaced); !errors.Is(err, ErrGeneratedConflict) {
		t.Fatal("lost the project directory identity", err)
	}
	empty()
	if err := workspace.seedModules(t.Context(), root); err != nil {
		t.Fatal(err)
	}
	from, err := os.Stat(filepath.Join(host, relative))
	if err != nil {
		t.Fatal(err)
	}
	cloned, err := os.Stat(filepath.Join(cache, relative))
	if err != nil || os.SameFile(from, cloned) || cloned.Size() != from.Size() {
		t.Fatal("no independent private source", err)
	}
}
