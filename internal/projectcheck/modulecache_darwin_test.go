package projectcheck

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/progresshans/godj/internal/gobuild"
	"github.com/progresshans/godj/internal/gobuild/modcache"
	"golang.org/x/mod/sumdb/dirhash"
)

// Observe the cache at the first build, before a Go command could silently
// download the same module and make an empty cache look like a successful clone.
func TestPrivateModuleCacheClonesPinnedSources(t *testing.T) {
	fixture := newGlobalFixture(t, 0)
	source, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const mod = "example.com/Library"
	const version = "v1.0.0"
	const extracted = "example.com/!library@" + version
	const download = "cache/download/example.com/!library/@v/" + version
	const declaration = "module " + mod + "\n\ngo 1.26.0\n"
	const code = "package library\n"
	write := func(t *testing.T, name string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	modPath := filepath.Join(fixture.project, "go.mod")
	site := []byte("module example.com/site\n\ngo 1.26.0\n\nrequire " + mod + " " + version + "\n")
	write(t, modPath, site)
	archive := filepath.Join(source, download+".zip")
	write(t, archive, nil)
	out, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(out)
	entry := func(name string, data []byte) {
		t.Helper()
		file, err := zw.CreateHeader(&zip.FileHeader{Name: mod + "@" + version + "/" + name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = file.Write(data); err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(source, extracted, name), data)
	}
	entry("go.mod", []byte(declaration))
	entry("library.go", []byte(code))
	entry("testdata/large.bin", make([]byte, 4<<20))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	sum, err := dirhash.HashZip(archive, dirhash.Hash1)
	if err != nil {
		t.Fatal(err)
	}
	modSum, err := dirhash.Hash1([]string{"go.mod"}, func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(declaration)), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(source, download+".mod"), []byte(declaration))
	write(t, filepath.Join(source, download+".info"), []byte(`{"Version":"v1.0.0","Time":"2026-01-01T00:00:00Z"}`))
	write(t, filepath.Join(source, download+".ziphash"), []byte("not an authority"))
	write(t, filepath.Join(source, extracted, "extra.go"), []byte("not part of the module"))
	sums := []byte(mod + " " + version + " " + sum + "\n" + mod + " " + version + "/go.mod " + modSum + "\n")
	sumPath := filepath.Join(fixture.project, "go.sum")
	write(t, sumPath, sums)
	original := filepath.Join(source, extracted, "library.go")
	env := append(fixture.environment, "GOMODCACHE="+source, "GOPROXY=off", "GOSUMDB=off")
	run := func(t *testing.T, environment []string, expect bool) {
		t.Helper()
		script := successfulScriptedBackend(t)
		var private string
		backend := backendFunc(func(ctx context.Context, interrupt <-chan struct{}, stage ProcessStage, c Command) ProcessResult {
			if stage == BuildStage {
				private = environmentValues(c.Env)["GOMODCACHE"]
				if private == "" || private == source {
					t.Fatal("module cache is not private")
				}
				path := filepath.Join(private, extracted, "library.go")
				if !expect {
					if files, err := os.ReadDir(private); err != nil || len(files) != 0 {
						t.Fatalf("unverified module published: %v %v", files, err)
					}
				} else {
					cloned, err := os.Stat(path)
					if err != nil {
						t.Fatal(err)
					}
					host, err := os.Stat(original)
					if err != nil || os.SameFile(host, cloned) {
						t.Fatal("clone shares inode with source", err)
					}
					if _, err := os.Lstat(filepath.Join(private, extracted, "extra.go")); !os.IsNotExist(err) {
						t.Fatal("unexpected ambient source", err)
					}
					if got, err := os.ReadFile(filepath.Join(private, download+".ziphash")); err != nil || string(got) != sum {
						t.Fatal("invalid private module sum", err)
					}
					cmd := exec.CommandContext(ctx, "go", "list", "-mod=readonly", "-f", "{{.Dir}}", mod)
					cmd.Dir, cmd.Env = c.Dir, c.Env
					data, err := cmd.Output()
					if err != nil || strings.TrimSpace(string(data)) != filepath.Dir(path) {
						t.Fatalf("go list did not use private module: %s %v", data, err)
					}
					if info, err := os.Stat(path); err != nil || !os.SameFile(info, cloned) {
						t.Fatal("Go replaced the clone", err)
					}
					if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
						t.Fatal(err)
					}
					if data, err := os.ReadFile(original); err != nil || string(data) != code {
						t.Fatal("private write escaped", err)
					}
				}
			}
			return script.Execute(ctx, interrupt, stage, c)
		})
		report := Run(Invocation{Context: t.Context(), CWD: fixture.project, Args: []string{"migrations", "check"}, Environment: environment, Backend: backend, Stdout: io.Discard, Stderr: io.Discard})
		if report.ExitCode != 0 || private == "" || report.TempCleanupAttempts != 1 || report.CleanupFailed != 0 {
			t.Fatalf("workspace lifecycle: %+v", report)
		}
		if _, err := os.Lstat(filepath.Dir(private)); !os.IsNotExist(err) {
			t.Fatal("workspace survived", err)
		}
	}
	t.Run("verified", func(t *testing.T) { run(t, env, true) })
	t.Run("cold", func(t *testing.T) { run(t, append(env, gobuild.ColdBuildEnvironment+"=1"), false) })
	t.Run("cache_off", func(t *testing.T) { run(t, append(env, "GOCACHE=off"), false) })
	t.Run("replaced", func(t *testing.T) {
		write(t, modPath, append(bytes.Clone(site), []byte("replace "+mod+" => ../local\n")...))
		defer write(t, modPath, site)
		run(t, env, false)
	})
	t.Run("conflicting_sums", func(t *testing.T) {
		write(t, sumPath, append(bytes.Clone(sums), []byte(mod+" "+version+" "+modSum+"\n")...))
		defer write(t, sumPath, sums)
		run(t, env, false)
	})
	t.Run("proxy_boundaries", func(t *testing.T) {
		// Even a redirected download directory must be outside the project.
		other := t.TempDir()
		if err := os.Mkdir(filepath.Join(other, "cache"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(fixture.project, filepath.Join(other, "cache", "download")); err != nil {
			t.Fatal(err)
		}
		m := map[string]string{"GOMODCACHE": other, "GOPROXY": "off"}
		src := modcache.Select(fixture.project, m)
		src.ConfigureProxy(m)
		if src.CanSeed() || m["GOPROXY"] != "off" {
			t.Fatal("project cache became an external source")
		}
		cache := filepath.Join(t.TempDir(), "a,b|c")
		if err := os.MkdirAll(filepath.Join(cache, "cache", "download"), 0700); err != nil {
			t.Fatal(err)
		}
		m["GOMODCACHE"] = cache
		src = modcache.Select(fixture.project, m)
		src.ConfigureProxy(m)
		if !src.CanSeed() || strings.Count(m["GOPROXY"], ",") != 1 || strings.Contains(m["GOPROXY"], "|") || !strings.HasSuffix(m["GOPROXY"], ",off") {
			t.Fatal("proxy list changed", m)
		}
	})
	t.Run("partial", func(t *testing.T) {
		marker := strings.TrimSuffix(archive, ".zip") + ".partial"
		write(t, marker, nil)
		defer func() {
			if err := os.Remove(marker); err != nil {
				t.Error(err)
			}
		}()
		run(t, env, false)
	})
	t.Run("no_lock", func(t *testing.T) {
		write(t, sumPath, nil)
		defer write(t, sumPath, sums)
		run(t, env, false)
	})
	t.Run("canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		working := t.TempDir()
		root, err := os.Open(fixture.project)
		if err != nil {
			t.Fatal(err)
		}
		defer root.Close()
		src := modcache.Select(fixture.project, map[string]string{"GOMODCACHE": source})
		if !src.CanSeed() {
			t.Fatal("verified source was unavailable")
		}
		if err := src.Seed(ctx, root, working); err != nil {
			t.Fatal(err)
		}
		if files, err := os.ReadDir(working); err != nil || len(files) != 0 {
			t.Fatal("canceled module cache left output", err)
		}
	})
	t.Run("wrong_sum", func(t *testing.T) {
		write(t, sumPath, bytes.ReplaceAll(sums, []byte(sum), []byte(modSum)))
		defer write(t, sumPath, sums)
		run(t, env, false)
	})
	t.Run("changed_extraction", func(t *testing.T) {
		write(t, original, []byte("package changed\n"))
		defer write(t, original, []byte(code))
		run(t, env, false)
	})
	t.Run("linked_source", func(t *testing.T) {
		path := original + ".saved"
		if err := os.Rename(original, path); err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := os.Rename(path, original); err != nil {
				t.Error(err)
			}
		}()
		if err := os.Symlink(path, original); err != nil {
			t.Fatal(err)
		}
		run(t, env, false)
	})
	t.Run("damaged_archive", func(t *testing.T) {
		data, err := os.ReadFile(archive)
		if err != nil {
			t.Fatal(err)
		}
		marker := bytes.Index(data, []byte(code))
		if marker < 0 {
			t.Fatal("archive fixture")
		}
		data[marker] ^= 1
		write(t, archive, data)
		run(t, env, false)
	})
}
