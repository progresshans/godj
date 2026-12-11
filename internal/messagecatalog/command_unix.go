//go:build darwin || linux

package messagecatalog

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/progresshans/godj/internal/gettextcatalog"
	"golang.org/x/sys/unix"
	"golang.org/x/text/language"
)

type Options struct {
	Project, Domain, Locale string
	Compile, Check          bool
}

// Run publishes a single PO, POT or MO. Cooperating writers lock the open
// destination directory; a bad source or unsuccessful tool never replaces it.
func Run(ctx context.Context, opts Options) (string, error) {
	if ctx == nil {
		return "", errors.New("missing context")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	tag, err := language.Parse(strings.ReplaceAll(opts.Locale, "_", "-"))
	if opts.Locale != "" && (err != nil || tag == language.Und) {
		return "", fmt.Errorf("invalid catalog locale %q", opts.Locale)
	}
	fileTag := tag
	if opts.Locale == "" {
		if opts.Compile {
			return "", errors.New("compilemessages requires --locale")
		}
		fileTag = language.English
	}
	moPath, err := gettextcatalog.Path(fileTag, opts.Domain)
	if err != nil {
		return "", err
	}
	dest := filepath.Join("locale", opts.Domain+".pot")
	if opts.Locale != "" {
		dest = filepath.Join("locale", filepath.FromSlash(moPath))
		if !opts.Compile {
			dest = strings.TrimSuffix(dest, ".mo") + ".po"
		}
	}
	root, err := os.OpenRoot(opts.Project)
	if err != nil {
		return "", err
	}
	defer root.Close()
	var template []byte
	if !opts.Compile {
		template, err = Extract(ctx, root.FS(), opts.Domain)
		if err != nil {
			return "", err
		}
	}
	dir := filepath.Dir(dest)
	if !opts.Check && !opts.Compile {
		if err := root.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
	}
	output, err := root.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer output.Close()
	lock, err := output.Open(".")
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return "", fmt.Errorf("catalog directory busy: %w", err)
	}
	name := filepath.Base(dest)
	old, mode, err := readRegular(output, name)
	if err != nil {
		return "", err
	}
	next := template
	inputName := name
	input := old
	switch {
	case opts.Compile:
		inputName = strings.TrimSuffix(name, ".mo") + ".po"
		input, _, err = readRegular(output, inputName)
		if err != nil {
			return "", err
		}
		if input == nil {
			return "", fmt.Errorf("%s: %w", inputName, fs.ErrNotExist)
		}
		next, err = gnu(ctx, "msgfmt", input, "--check", "--no-hash", "--endianness=little", "-o", "-", "-")
		if err == nil {
			_, err = gettextcatalog.Parse(next, tag)
		}
	case opts.Locale != "" && old == nil:
		locale := strings.ReplaceAll(tag.String(), "-", "_")
		next, err = gnu(ctx, "msginit", template, "--no-translator", "--no-wrap", "--locale="+locale, "--input=-", "--output-file=-")
	case opts.Locale != "":
		next, err = merge(ctx, old, template)
	}
	if err != nil {
		return "", err
	}
	if len(next) == 0 || len(next) > gettextcatalog.MaxBytes {
		return "", errors.New("empty or oversized catalog output")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if bytes.Equal(next, old) {
		return filepath.ToSlash(dest), nil
	}
	if opts.Check {
		return "", fmt.Errorf("%s is missing or stale", dest)
	}
	// Re-read the human-edited PO before commit. In particular, a compile must
	// not publish a stale translation if the editor saved during msgfmt.
	latest, _, err := readRegular(output, inputName)
	if err != nil {
		return "", err
	}
	if (latest == nil) != (input == nil) || !bytes.Equal(latest, input) {
		return "", fmt.Errorf("%s changed during catalog preparation", inputName)
	}
	if err := publish(ctx, output, name, next, mode); err != nil {
		return "", err
	}
	return filepath.ToSlash(dest), nil
}

func readRegular(root *os.Root, name string) ([]byte, fs.FileMode, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0o644, nil
	}
	if err != nil {
		return nil, 0, err
	}
	if !info.Mode().IsRegular() || info.Size() > gettextcatalog.MaxBytes {
		return nil, 0, fmt.Errorf("%s must be a regular catalog within %d bytes", name, gettextcatalog.MaxBytes)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, 0, err
	}
	data, readErr := io.ReadAll(io.LimitReader(f, gettextcatalog.MaxBytes+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return nil, 0, err
	}
	if len(data) > gettextcatalog.MaxBytes {
		return nil, 0, fmt.Errorf("%s exceeds the catalog limit", name)
	}
	return data, info.Mode().Perm(), nil
}

func gnu(ctx context.Context, tool string, input []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Stdin = bytes.NewReader(input)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "TZ=UTC", "SOURCE_DATE_EPOCH=0")
	var diagnostic bytes.Buffer
	cmd.Stderr = &diagnostic
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%s: %w: %s", tool, err, strings.TrimSpace(diagnostic.String()))
	}
	return out, nil
}

func merge(ctx context.Context, previous, template []byte) ([]byte, error) {
	// msgmerge accepts just one input on stdin. Keep the translator's original
	// outside its write paths and read the prepared translation from stdout.
	f, err := os.CreateTemp("", "godj-translation-*.po")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(previous)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return nil, err
	}
	return gnu(ctx, "msgmerge", template, "--quiet", "--previous", "--no-wrap", "--output-file=-", f.Name(), "-")
}

func publish(ctx context.Context, root *os.Root, name string, data []byte, mode fs.FileMode) error {
	temp := ".godj-messages-" + rand.Text()
	f, err := root.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(mode)
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return root.Rename(temp, name)
}
