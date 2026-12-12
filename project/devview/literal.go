// Package devview serves literals for runserver's private templ overlay.
// Applications use ordinary templ components. Production files and external
// components never import this package for live updates.
package devview

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	templruntime "github.com/a-h/templ/runtime"
)

// A candidate process owns its watch root until it has drained all requests.
// Keep that root out of the compiled source so identical builds can be reused.
var current = sync.OnceValues(openDirectory)

func openDirectory() (string, *templruntime.StringLoader) {
	root := os.Getenv("TEMPL_DEV_MODE_WATCH_ROOT")
	if !filepath.IsAbs(root) || !filepath.IsAbs(os.Getenv("TEMPL_DEV_MODE_ROOT")) {
		return "", nil
	}
	return root, templruntime.NewStringLoader(root)
}

// WriteString reads a project-relative literal from templ's watch files. Only
// calls generated for the current project are routed here by the CLI.
func WriteString(source string, w io.Writer, index int, fallback string) error {
	root, loader := current()
	if loader == nil || w == nil || index < 1 || !filepath.IsLocal(source) || filepath.Clean(source) != source || !strings.HasSuffix(source, ".templ") {
		return errors.New("devview: invalid development literal")
	}
	value, err := loader.GetWatchedString(filepath.Join(root, source), index, fallback)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, value)
	return err
}
