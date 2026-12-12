// Command localized serves a small multilingual library desk.
package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/progresshans/godj/apps"
	"github.com/progresshans/godj/forms"
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/validation"
	"github.com/progresshans/godj/web"
)

//go:embed locale/*/LC_MESSAGES/library.mo locale/*/LC_MESSAGES/validation.mo
var translations embed.FS

func application(ctx context.Context) (*web.Application, error) {
	languages, err := i18n.NewLanguages(i18n.Config{Default: "en", Supported: []string{"en", "fr-CA", "pl", "es"}, CookieName: "godj_language"})
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(translations, "locale")
	if err != nil {
		return nil, err
	}
	catalog, err := languages.LoadCatalog(ctx, files, "library")
	if err != nil {
		return nil, err
	}
	validationCatalog, err := forms.LoadErrorCatalog(ctx, languages, files)
	if err != nil {
		return nil, err
	}
	countSpec, err := bookCountSpec()
	if err != nil {
		return nil, err
	}
	configured, err := settings.New(settings.Definition{ProjectName: "library", InstalledApps: []apps.Config{{Name: "example.com/librarydesk", Label: "library"}}})
	if err != nil {
		return nil, err
	}
	returnDeadline := time.Date(2026, time.December, 12, 4, 30, 5, 123456000, time.UTC)
	desk := func(request *web.Request) (web.Response, error) {
		locale := languages.Select(request.HTTP())
		messages := validationCatalog.For(locale.Tag())
		status := http.StatusOK
		count := int64(1)
		rawCount := "1"
		var failures []bookCountError
		if input, ok := request.HTTP().URL.Query()["count"]; ok {
			rawCount = input[0]
			bound, err := countSpec.Bind(request.Context(), forms.NewData(map[string][]string{"count": input}), nil)
			if err != nil {
				return web.Response{}, err
			}
			if bound.Valid() {
				count, _ = bound.Cleaned().Integer("count")
			} else {
				status = http.StatusBadRequest
				for _, v := range bound.Errors().All() {
					shown := countSpec.ErrorMessage(messages, v)
					lang := shown.Language.String()
					// The project writes its original messages in English.
					if lang == "und" {
						lang = "en"
					}
					failures = append(failures, bookCountError{Code: string(v.Code()), Text: shown.Text, Language: lang})
				}
			}
		}
		zone := timezone.UTC()
		if name := request.HTTP().URL.Query().Get("tz"); name != "" {
			selected, err := timezone.Parse(name)
			if err != nil {
				return web.HTML(http.StatusBadRequest, []byte("Invalid time zone"))
			}
			zone = selected
		}
		formats := i18n.FormatsFor(locale.Tag(), i18n.FormatOptions{DisplayZone: zone})
		due, err := formats.DisplayDateTime(returnDeadline, i18n.LongDateTime)
		if err != nil {
			return web.Response{}, err
		}
		msgs := catalog.For(locale.Tag())
		shown := deskView{
			Language: locale.Tag().String(),
			Input:    rawCount, Errors: failures,
			Due:      due,
			Action:   i18n.Pgettext(msgs, "catalog action", "Open"),
			State:    i18n.Pgettext(msgs, "catalog state", "Open"),
			Count:    strconv.FormatInt(count, 10),
			Books:    i18n.Ngettext(msgs, "book", "books", count),
			Reserved: i18n.Npgettext(msgs, "reserved", "book", "books", count),
		}
		response, err := request.RenderHTML(status, deskPage(msgs, shown).Render)
		if err != nil {
			return web.Response{}, err
		}
		return response.WithHeaders(locale.Headers(response.Header()))
	}
	return web.NewApplication(web.Config{Settings: configured, Routes: []web.Route{{Name: "library:desk", Method: http.MethodGet, Path: "/", Handler: desk}}})
}

type deskView struct {
	Language, Action, State, Count, Books, Reserved string
	Due                                             i18n.InstantDisplay
	Input                                           string
	Errors                                          []bookCountError
}

type bookCountError struct{ Code, Text, Language string }

func bookCountSpec() (forms.Spec, error) {
	field, err := forms.IntegerField("count",
		forms.WithErrorMessage("required", func(m i18n.Messages) i18n.Translation {
			return i18n.Translate(m, "Enter the number of books.")
		}),
		forms.WithValidators(forms.FieldValidatorFunc(func(value forms.Value) validation.Errors {
			n, ok := value.AsInteger()
			if ok && n < 0 {
				return validation.NewErrors(validation.New("count", "min_value", validation.NewParam("limit_value", "0")))
			}
			return validation.Errors{}
		})))
	if err != nil {
		return forms.Spec{}, err
	}
	return forms.NewSpec([]forms.Field{field})
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8000", "HTTP listen address")
	flag.Parse()
	app, err := application(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	l, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Library desk at http://%s\n", l.Addr())
	server := http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second}
	if err := server.Serve(l); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
