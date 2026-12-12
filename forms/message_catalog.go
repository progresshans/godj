package forms

import (
	"archive/zip"
	"bytes"
	"context"
	_ "embed"
	"errors"
	"io/fs"
	"strings"
	"sync"

	"github.com/progresshans/godj/i18n"
)

//go:embed locale/validation-django61.zip
var validationCatalogData []byte

var validationFiles = sync.OnceValues(func() (*zip.Reader, error) {
	return zip.NewReader(bytes.NewReader(validationCatalogData), int64(len(validationCatalogData)))
})

var validationLanguages = sync.OnceValues(func() (*i18n.Languages, error) {
	files, err := validationFiles()
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	tags := make([]string, 0, len(entries))
	for _, e := range entries {
		tags = append(tags, strings.ReplaceAll(e.Name(), "_", "-"))
	}
	return i18n.NewLanguages(i18n.Config{Default: "en", Supported: tags})
})

var defaultValidationCatalog = sync.OnceValues(func() (*i18n.Catalog, error) {
	languages, err := validationLanguages()
	if err != nil {
		return nil, err
	}
	files, err := validationFiles()
	if err != nil {
		return nil, err
	}
	return languages.LoadCatalog(context.Background(), files, "validation")
})

// LoadErrorCatalog prepares the validation domain at startup. A nil language
// policy uses the shipped languages with an English default. A project locale
// root can supply <locale>/LC_MESSAGES/validation.mo. Its messages take
// precedence at the same language. All subsequent rendering uses memory only.
func LoadErrorCatalog(ctx context.Context, languages *i18n.Languages, project fs.FS) (*i18n.Catalog, error) {
	if ctx == nil {
		return nil, errors.New("forms: validation catalogs require a context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if languages == nil && project == nil {
		catalog, err := defaultValidationCatalog()
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return catalog, nil
	}
	files, err := validationFiles()
	if err != nil {
		return nil, err
	}
	if languages == nil {
		languages, err = validationLanguages()
		if err != nil {
			return nil, err
		}
	}
	if project != nil {
		return languages.LoadCatalog(ctx, project, "validation", files)
	}
	return languages.LoadCatalog(ctx, files, "validation")
}
