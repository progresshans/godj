package sourceaudit

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"
)

func TestNativeFilesIgnoreRepeatedCheckoutPrefix(t *testing.T) {
	root := filepath.Join(t.TempDir(), strings.Repeat("long checkout ", 9))
	var output strings.Builder
	want := map[string]struct{}{}
	for i := range 1200 {
		name := fmt.Sprintf("assets/entry %04d.txt", i)
		fmt.Fprintf(&output, "%q\n", filepath.Join(root, filepath.FromSlash(name)))
		want[name] = struct{}{}
	}
	name := "assets/quoted-\"-and-newline-\n.txt"
	record := strconv.Quote(filepath.Join(root, filepath.FromSlash(name)))
	fmt.Fprintf(&output, "\n%s\n%s\n", record, record)
	want[name] = struct{}{}
	if output.Len() <= 128<<10 {
		t.Fatal("fixture must exceed the old stdout capture")
	}
	files, err := nativeFiles(strings.NewReader(output.String()), root, len(want))
	if err != nil || !maps.Equal(files, want) {
		t.Fatalf("read %d of %d expected names: %v", len(files), len(want), err)
	}
}

func TestNativeFilesRejectInvalidInventory(t *testing.T) {
	root := t.TempDir()
	valid := strconv.Quote(filepath.Join(root, "first.go")) + "\n"
	next := strconv.Quote(filepath.Join(root, "last.go"))
	for _, tc := range []struct {
		name string
		last string
	}{
		{"unterminated", next},
		{"malformed", "not a Go string\n"},
		{"oversized", strings.Repeat("a", 128<<10) + "\n"},
		{"relative", strconv.Quote("relative.go") + "\n"},
		{"root", strconv.Quote(root) + "\n"},
		{"outside", strconv.Quote(filepath.Join(filepath.Dir(root), "other", "file.go")) + "\n"},
		{"over owner limit", next + "\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files, err := nativeFiles(strings.NewReader(valid+tc.last), root, 1)
			if err == nil || files != nil {
				t.Fatalf("accepted a partial inventory: files=%v error=%v", files, err)
			}
		})
	}
	failure := errors.New("reading interrupted")
	files, err := nativeFiles(io.MultiReader(strings.NewReader(valid), iotest.ErrReader(failure)), root, 1)
	if !errors.Is(err, failure) || files != nil {
		t.Fatalf("lost read failure: files=%v error=%v", files, err)
	}
}
