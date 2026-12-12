package gobuild

import (
	"cmp"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/mod/sumdb/dirhash"
	modzip "golang.org/x/mod/zip"
	"golang.org/x/sys/unix"
)

// Limit speculative work. Most modules cost less to fetch from the local
// proxy on demand. The largest three account for most of a fresh site's bytes.
const (
	minCloneArchive = 4 << 20
	maxCloneModules = 3
	maxCloneInput   = 1 << 20
	maxCloneFiles   = 8192
	maxCloneBytes   = 256 << 20 // per module, including its archive
)

type moduleClone struct {
	mod       module.Version
	archive   string
	directory string
	size      int64
	sum       string
}

// Seed prepares an isolated cache before running any project code.
// Go still resolves the graph, checks go.sum and downloads unseeded modules.
// A miss, including a failed verification, falls back to the existing proxy.
// Never fall back to copying all the bytes or publishing a partial tree.
func (src ModuleSource) Seed(ctx context.Context, project *os.File, workspace string) error {
	source := src.cache
	if ctx.Err() != nil || source == "" || project == nil {
		return nil
	}
	candidates := moduleCandidates(ctx, project, source)
	if len(candidates) == 0 {
		return nil
	}
	staging, err := os.MkdirTemp(workspace, "module-inputs-")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var workers sync.WaitGroup
	for _, candidate := range candidates {
		workers.Go(func() {
			if err := candidate.prepare(ctx, source, staging); err != nil {
				cancel()
			}
		})
	}
	workers.Wait()
	// rename(2) only replaces an empty directory. The original workspace owns
	// cleanup of the published directory, even if a later child is canceled.
	if ctx.Err() == nil && unix.Rename(staging, filepath.Join(workspace, "gomodcache")) == nil {
		return nil
	}
	return os.RemoveAll(staging)
}

func moduleCandidates(ctx context.Context, project *os.File, source string) []moduleClone {
	data, err := readModuleInput(project, "go.mod")
	if err != nil {
		return nil
	}
	manifest, err := modfile.Parse("go.mod", data, nil)
	if err != nil || len(manifest.Require) == 0 || len(manifest.Require) > 1024 {
		return nil
	}
	data, err = readModuleInput(project, "go.sum")
	if err != nil {
		return nil
	}
	sums := make(map[module.Version]string)
	for line := range strings.Lines(string(data)) {
		fields := strings.Fields(line)
		if len(fields) != 3 || !strings.HasPrefix(fields[2], "h1:") || strings.HasSuffix(fields[1], "/go.mod") {
			continue
		}
		v := module.Version{Path: fields[0], Version: fields[1]}
		if prior, exists := sums[v]; exists && prior != fields[2] {
			return nil
		}
		sums[v] = fields[2]
	}
	var candidates []moduleClone
	// Do not prepare the replaced side of a project override.
	replaced := make(map[module.Version]bool)
	for _, r := range manifest.Replace {
		replaced[r.Old] = true
	}
	for _, req := range manifest.Require {
		if ctx.Err() != nil {
			return nil
		}
		m := req.Mod
		sum, exists := sums[m]
		if !exists || replaced[m] || replaced[module.Version{Path: m.Path}] || module.Check(m.Path, m.Version) != nil || module.CanonicalVersion(m.Version) != m.Version {
			continue
		}
		delete(sums, m)
		path, err := module.EscapePath(m.Path)
		if err != nil {
			continue
		}
		version, err := module.EscapeVersion(m.Version)
		if err != nil {
			continue
		}
		archive := filepath.Join("cache", "download", path, "@v", version+".zip")
		info, err := os.Lstat(filepath.Join(source, archive))
		if err != nil || !info.Mode().IsRegular() || info.Size() < minCloneArchive || info.Size() > maxCloneBytes {
			continue
		}
		if _, err := os.Lstat(filepath.Join(source, strings.TrimSuffix(archive, ".zip")+".partial")); !os.IsNotExist(err) {
			continue
		}
		directory := path + "@" + version
		if dir, err := os.Lstat(filepath.Join(source, directory)); err != nil || !dir.IsDir() {
			continue
		}
		candidates = append(candidates, moduleClone{m, archive, directory, info.Size(), sum})
	}
	slices.SortStableFunc(candidates, func(a, b moduleClone) int { return cmp.Compare(b.size, a.size) })
	return candidates[:min(len(candidates), maxCloneModules)]
}

func readModuleInput(root *os.File, name string) ([]byte, error) {
	fd, err := unix.Openat(int(root.Fd()), name, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxCloneInput {
		return nil, fs.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxCloneInput+1))
	if err != nil || len(data) > maxCloneInput {
		return nil, fs.ErrInvalid
	}
	return data, nil
}

func (c moduleClone) prepare(ctx context.Context, source, stage string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	archive := filepath.Join(stage, c.archive)
	size, err := cloneModuleFile(source, stage, c.archive, maxCloneBytes)
	if err != nil || size != c.size {
		return fs.ErrInvalid
	}
	checked, err := modzip.CheckZip(c.mod, archive)
	if err != nil || len(checked.Valid) > maxCloneFiles {
		return fs.ErrInvalid
	}

	// Check the archive and the exact private files separately. Both must
	// match the project's h1. Do not trust an ambient .ziphash or copy extra files.
	archiveOK := make(chan bool, 1)
	go func() {
		hash, err := dirhash.HashZip(archive, func(names []string, open func(string) (io.ReadCloser, error)) (string, error) {
			return dirhash.Hash1(names, func(name string) (io.ReadCloser, error) {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				r, err := open(name)
				if err != nil {
					return nil, err
				}
				return &moduleReader{ctx, r}, nil
			})
		})
		archiveOK <- err == nil && hash == c.sum
	}()
	remaining := maxCloneBytes - size
	prefix := c.mod.Path + "@" + c.mod.Version + "/"
	hash, err := dirhash.Hash1(checked.Valid, func(name string) (io.ReadCloser, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		rel := filepath.Join(c.directory, strings.TrimPrefix(name, prefix))
		n, err := cloneModuleFile(source, stage, rel, remaining)
		if err != nil {
			return nil, err
		}
		remaining -= n
		r, err := os.Open(filepath.Join(stage, rel))
		if err != nil {
			return nil, err
		}
		return &moduleReader{ctx, r}, nil
	})
	if ok := <-archiveOK; !ok || err != nil || hash != c.sum {
		return fs.ErrInvalid
	}
	return os.WriteFile(archive+"hash", []byte(hash), 0600)
}

type moduleReader struct {
	ctx context.Context
	io.ReadCloser
}

func (r *moduleReader) Read(buf []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.ReadCloser.Read(buf)
}

func cloneModuleFile(source, stage, relative string, limit int64) (int64, error) {
	if !filepath.IsLocal(relative) {
		return 0, fs.ErrInvalid
	}
	fd, err := unix.Open(filepath.Join(source, relative), unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NONBLOCK|unix.O_NOFOLLOW_ANY, 0)
	if err != nil {
		return 0, err
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return 0, err
	}
	if st.Mode&unix.S_IFMT != unix.S_IFREG || st.Size < 0 || st.Size > limit || st.Flags&(unix.UF_IMMUTABLE|unix.UF_APPEND|unix.SF_IMMUTABLE|unix.SF_APPEND) != 0 {
		return 0, fs.ErrInvalid
	}
	dest := filepath.Join(stage, relative)
	if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
		return 0, err
	}
	if err := unix.Fclonefileat(fd, unix.AT_FDCWD, dest, unix.CLONE_NOOWNERCOPY); err != nil {
		return 0, err
	}
	info, err := os.Lstat(dest)
	if err != nil || !info.Mode().IsRegular() || info.Size() != st.Size {
		return 0, fs.ErrInvalid
	}
	return st.Size, nil
}
