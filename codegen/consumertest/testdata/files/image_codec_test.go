package consumer_test

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"testing"

	"example.com/godj-files/models"
	"github.com/progresshans/godj/forms"
	formmodel "github.com/progresshans/godj/forms/model"
	"github.com/progresshans/godj/storage"
	"github.com/progresshans/godj/uploads"
)

//go:embed image-codec-reference.json
var nativeImageCodecs []byte

//go:embed apng-reference.json
var nativeAPNG []byte

//go:embed webp-reference.json
var nativeWebP []byte

//go:embed bigtiff-reference.json
var nativeBigTIFF []byte

func runImageCodecs(t *testing.T, database fileBackend, backend storage.Backend, label string, spec forms.Spec) {
	t.Helper()
	type observation struct {
		Django, Python, Pillow string
		Payloads               map[string]string
		Cases                  []struct {
			Name, Filename string
			Valid          bool
			Cleaned        struct {
				Format                string
				ContentType           string `json:"content_type"`
				Width, Height, Frames int
			}
		}
	}
	reference := observation{Payloads: map[string]string{}}
	for _, source := range []struct {
		data   []byte
		prefix string
	}{{nativeImageCodecs, ""}, {nativeAPNG, "apng_"}, {nativeWebP, "webp_"}, {nativeBigTIFF, "bigtiff_"}} {
		var part observation
		if err := json.Unmarshal(source.data, &part); err != nil {
			t.Fatal(err)
		}
		if part.Django != "6.1" || part.Python != "3.14.3" || part.Pillow != "12.3.0" {
			t.Fatal("wrong native codec version")
		}
		for name, value := range part.Payloads {
			reference.Payloads[source.prefix+name] = value
		}
		for _, item := range part.Cases {
			item.Name = source.prefix + item.Name
			reference.Cases = append(reference.Cases, item)
		}
	}
	payload := func(name string) []byte {
		t.Helper()
		content, err := base64.StdEncoding.DecodeString(reference.Payloads[name])
		if err != nil || len(content) == 0 {
			t.Fatal("missing native codec bytes", name, err)
		}
		return content
	}
	selected := map[string]bool{"bmp_palette": true, "dib_rgb": true, "tiff_pages": true, "tiff_bigendian16": true, "tiff_tile": true, "apng_rgba": true, "apng_poster": true, "apng_palette4": true, "apng_adam7": true, "webp_lossy": true, "webp_lossless": true, "webp_compressed_alpha": true, "webp_mixed": true}
	for _, name := range []string{"bigtiff_le_pages", "bigtiff_be_gray16", "bigtiff_be_tile", "bigtiff_le_strips"} {
		selected[name] = true
	}
	for _, observed := range reference.Cases {
		if !selected[observed.Name] {
			continue
		}
		delete(selected, observed.Name)
		t.Run(observed.Name, func(t *testing.T) {
			ctx := t.Context()
			if !observed.Valid {
				t.Fatal("native codec was not accepted")
			}
			content := payload(observed.Name)
			file, err := uploads.NewFile(observed.Filename, "application/x-untrusted", content)
			if err != nil {
				t.Fatal(err)
			}
			title := label + "-codec-" + observed.Name
			bound, err := formmodel.BindInstance(ctx, models.PhotographObjects, spec, forms.NewDataWithFiles(map[string][]string{"title": {title}, "width": {"999"}}, map[string][]uploads.File{"photo": {file}}), nil, formmodel.PostClean{})
			if err != nil || bound.BoundForm().Form().Valid() {
				t.Fatal("excluded image was accepted", err)
			}
			issues := bound.BoundForm().Form().Errors().All()
			if len(issues) != 1 || issues[0].Code() != "unsupported_image" {
				t.Fatal("missing unsupported format diagnostic", issues)
			}
			if _, err := bound.Prepare(); err == nil {
				t.Fatal("excluded image reached publication")
			}
			rows, err := models.PhotographObjects.Using(database).Filter(models.PhotographFields.Title.Exact(title)).All(ctx)
			if err != nil || len(rows) != 0 {
				t.Fatal("excluded image persisted", err)
			}

		})
	}
	if len(selected) != 0 {
		t.Fatal("required codec observation missing")
	}
}
