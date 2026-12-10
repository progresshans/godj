//go:build darwin || linux

package projectcheck

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDevelopmentViewsDropUnreferencedComponentsAfterDiscovery(t *testing.T) {
	root := t.TempDir()
	page := filepath.Join(root, "app", "page.templ")
	label := filepath.Join(root, "labels", "label.templ")
	old := &runserverSource{root: root, components: map[string][]byte{
		page: []byte("package app\n\ntempl Page() {\n<p>Page</p>\n}\n"),
	}}
	views, err := prepareDevelopmentViews(t.Context(), old, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	next := &runserverSource{root: root, components: map[string][]byte{
		label: []byte("package labels\n\ntempl Label() {\n<span>Label</span>\n}\n"),
	}}
	if grew, err := views.expand(t.Context(), next); !grew || err != nil {
		t.Fatalf("discover new package: grew=%t err=%v", grew, err)
	}
	if grew, err := views.expand(t.Context(), next); grew || err != nil || !views.matches(next) {
		t.Fatalf("finish discovery: grew=%t err=%v", grew, err)
	}
	document, err := os.ReadFile(views.overlay)
	if err != nil {
		t.Fatal(err)
	}
	var overlay struct{ Replace map[string]string }
	if err := json.Unmarshal(document, &overlay); err != nil {
		t.Fatal(err)
	}
	if len(overlay.Replace) != 1 || overlay.Replace[filepath.Join(root, "labels", "label_templ.go")] != views.pages[label].compiled {
		t.Fatalf("unexpected active overlay: %v", overlay.Replace)
	}
	next.components[label] = []byte("package labels\n\ntempl Label() {\n<span>Changed during discovery</span>\n}\n")
	if _, err := views.expand(t.Context(), next); !errors.Is(err, errRunserverSource) {
		t.Fatalf("edited staged input: %v", err)
	}
}
