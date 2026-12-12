//go:build darwin || linux

// Package modcache supplies read-only proxy and verified module inputs for private Go builds.
package modcache

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/progresshans/godj/internal/gobuild"
)

// Source identifies the external, read-only inputs to a single private
// build. Its zero value leaves both the proxy and the empty cache alone.
type Source struct {
	proxy string
	cache string
}

// Select looks for Go's file proxy outside the project. A redirected
// download tree can still act as a proxy but is not a source of extracted files.
func Select(root string, env map[string]string) Source {
	candidates := []string{env["GOMODCACHE"]}
	if path := env["GOPATH"]; path != "" {
		first, _, _ := strings.Cut(path, string(os.PathListSeparator))
		candidates = append(candidates, filepath.Join(first, "pkg", "mod"))
	}
	if home := env["HOME"]; home != "" {
		candidates = append(candidates, filepath.Join(home, "go", "pkg", "mod"))
	}
	for _, candidate := range candidates {
		cache, ok := externalModuleDirectory(candidate, root)
		if !ok {
			continue
		}
		tree := filepath.Join(cache, "cache", "download")
		physical, ok := externalModuleDirectory(tree, root)
		if !ok {
			continue
		}
		proxy := (&url.URL{Scheme: "file", Path: filepath.ToSlash(physical)}).String()
		// A cache path cannot introduce additional fallback proxies.
		src := Source{proxy: strings.NewReplacer(",", "%2C", "|", "%7C").Replace(proxy)}
		if runtime.GOOS == "darwin" && physical == tree && env[gobuild.ColdBuildEnvironment] != "1" && env["GOCACHE"] != "off" {
			src.cache = cache
		}
		return src
	}
	return Source{}
}

// ConfigureProxy adds the local proxy while preserving the caller's fallback.
func (src Source) ConfigureProxy(env map[string]string) {
	if src.proxy == "" {
		return
	}
	upstream := env["GOPROXY"]
	if upstream == "" {
		upstream = "https://proxy.golang.org,direct"
	}
	env["GOPROXY"] = src.proxy + "," + upstream
}

// CanSeed reports whether this build may try private copy-on-write clones.
func (src Source) CanSeed() bool { return src.cache != "" }

func externalModuleDirectory(candidate, projectRoot string) (string, bool) {
	if !filepath.IsAbs(candidate) || !filepath.IsAbs(projectRoot) {
		return "", false
	}
	project, err := filepath.EvalSymlinks(projectRoot)
	if err != nil {
		return "", false
	}
	physical, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return "", false
	}
	// APFS can spell the same directory with different case or Unicode
	// normalization. Check parent identities in both directions.
	if !separateDirectories(project, physical) || !separateDirectories(physical, project) {
		return "", false
	}
	return physical, true
}

func separateDirectories(parent, child string) bool {
	anchor, err := os.Lstat(parent)
	if err != nil || !anchor.IsDir() {
		return false
	}
	for {
		info, err := os.Lstat(child)
		if err != nil || !info.IsDir() || os.SameFile(anchor, info) {
			return false
		}
		up := filepath.Dir(child)
		if up == child {
			return true
		}
		child = up
	}
}
