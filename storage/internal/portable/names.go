// Package portable defines the name and input rules shared by storage backends.
package portable

import (
	"encoding/base32"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const StagingDirectory = ".godj-staging"
const MaximumNameLength = 1024

var ErrNameTooLong = errors.New("insufficient room for a collision suffix")

func ValidName(name string) bool {
	if len(name) > MaximumNameLength*utf8.UTFMax || !fs.ValidPath(name) || name == "." ||
		utf8.RuneCountInString(name) > MaximumNameLength || strings.ContainsAny(name, `\:<>"|?*`) ||
		strings.ContainsFunc(name, unicode.IsControl) {
		return false
	}
	for _, component := range strings.Split(name, "/") {
		if len(component) > 255 || strings.EqualFold(component, StagingDirectory) ||
			strings.HasSuffix(component, ".") || strings.HasSuffix(component, " ") ||
			reservedDevice(component) {
			return false
		}
	}
	return true
}

func reservedDevice(component string) bool {
	stem, _, _ := strings.Cut(component, ".")
	stem = strings.ToUpper(stem)
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if !strings.HasPrefix(stem, "COM") && !strings.HasPrefix(stem, "LPT") {
		return false
	}
	digit, size := utf8.DecodeRuneInString(stem[3:])
	return 3+size == len(stem) && strings.ContainsRune("123456789¹²³", digit)
}

// AlternativeName preserves compound suffixes like Django's PurePath.suffixes. The random
// spelling is not a contract; it remains seven alphanumeric characters.
func AlternativeName(name string, limit, maxBytes int, random io.Reader) (string, error) {
	directory, base := path.Split(name)
	root, ext := base, ""
	offset := len(base) - len(strings.TrimLeft(base, "."))
	if dot := strings.IndexByte(base[offset:], '.'); dot >= 0 {
		root, ext = base[:offset+dot], base[offset+dot:]
	}
	available := limit - utf8.RuneCountInString(directory+ext) - 8
	runes := []rune(root)
	if available < 1 {
		return "", ErrNameTooLong
	}
	if len(runes) > available {
		root = string(runes[:available])
	}
	// The portable component limit and a provider's complete key byte limit
	// both apply after the suffix is added. Never split a UTF-8 code point.
	availableBytes := 255 - len(ext) - 8
	if maxBytes > 0 {
		availableBytes = min(availableBytes, maxBytes-len(directory)-len(ext)-8)
	}
	for len(root) > availableBytes && root != "" {
		_, size := utf8.DecodeLastRuneInString(root)
		root = root[:len(root)-size]
	}
	if root == "" {
		return "", ErrNameTooLong
	}
	var entropy [5]byte
	if _, err := io.ReadFull(random, entropy[:]); err != nil {
		return "", err
	}
	suffix := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(entropy[:])[:7]
	return directory + root + "_" + suffix + ext, nil
}
