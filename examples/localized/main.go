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
	"github.com/progresshans/godj/i18n"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/timezone"
	"github.com/progresshans/godj/web"
)

//go:embed locale/*/LC_MESSAGES/library.mo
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
	configured, err := settings.New(settings.Definition{ProjectName: "library", InstalledApps: []apps.Config{{Name: "example.com/librarydesk", Label: "library"}}})
	if err != nil {
		return nil, err
	}
	returnDeadline := time.Date(2026, time.December, 12, 4, 30, 5, 123456000, time.UTC)
	desk := func(request *web.Request) (web.Response, error) {
		count := int64(1)
		if v := request.HTTP().URL.Query().Get("count"); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				return web.HTML(http.StatusBadRequest, []byte("Invalid count"))
			}
			count = n
		}
		locale := languages.Select(request.HTTP())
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
			Due:      due,
			Action:   i18n.Pgettext(msgs, "catalog action", "Open"),
			State:    i18n.Pgettext(msgs, "catalog state", "Open"),
			Count:    strconv.FormatInt(count, 10),
			Books:    i18n.Ngettext(msgs, "book", "books", count),
			Reserved: i18n.Npgettext(msgs, "reserved", "book", "books", count),
		}
		response, err := request.RenderHTML(http.StatusOK, deskPage(msgs, shown).Render)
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
