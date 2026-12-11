package server_test

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/progresshans/godj/apps"
	projectserver "github.com/progresshans/godj/project/server"
	"github.com/progresshans/godj/settings"
	"github.com/progresshans/godj/web"
)

func TestOfficialServerComposesStandardHandlersAndBufferedPages(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	configured, err := settings.New(settings.Definition{ProjectName: "example", InstalledApps: []apps.Config{{Name: "example.com/site", Label: "site"}}})
	if err != nil {
		t.Fatal(err)
	}
	var finished atomic.Bool
	stream := web.HTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.PathValue("id")+"\n")
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
			return
		}
		<-r.Context().Done()
		finished.Store(true)
	}))
	page := func(r *web.Request) (web.Response, error) {
		return r.RenderHTML(200, func(_ context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>page</p>")
			switch r.HTTP().URL.Query().Get("case") {
			case "error":
				return errors.New("private render error")
			case "limit":
				_, _ = io.WriteString(w, strings.Repeat("!", 100))
			}
			return err
		})
	}
	guard := func(next web.Handler) web.Handler {
		return func(r *web.Request) (web.Response, error) {
			if strings.HasPrefix(r.Path(), "/events/") && r.HTTP().Header.Get("X-Example-Access") != "allowed" {
				return web.NewResponse(http.StatusForbidden, nil, nil)
			}
			result, err := next(r)
			if err != nil {
				return web.Response{}, err
			}
			return result.WithHeaders(http.Header{"X-GoDj-Policy": {"checked"}})
		}
	}
	app, err := web.NewApplication(web.Config{Settings: configured, MaxResponseBytes: 16, Middleware: []web.Middleware{guard},
		Routes: []web.Route{{Name: "site:page", Method: "GET", Path: "/", Handler: page}, {Name: "site:events", Method: "GET", Path: "/events/<int64:id>", Handler: stream}}})
	if err != nil {
		t.Fatal(err)
	}
	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Header().Set("X-Outer", "yes"); app.ServeHTTP(w, r) })
	ready := make(chan string, 1)
	result := make(chan error, 1)
	go func() {
		result <- projectserver.Run(ctx, projectserver.Config{
			Start: func(context.Context) (projectserver.Runtime, error) {
				return projectserver.Runtime{Application: wrapped, Stop: func(context.Context) error {
					if !finished.Load() {
						return errors.New("resources closed before direct handler returned")
					}
					return nil
				}}, nil
			},
			Listen: func(context.Context) (net.Listener, error) { return net.Listen("tcp", "127.0.0.1:0") },
			Ready: func(_ context.Context, info projectserver.ListenerInfo) error {
				ready <- "http://" + info.Address
				return nil
			},
		})
	}()
	base := receive(t, ready)
	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	for _, tc := range []struct {
		path, body string
		status     int
	}{{"/", "<p>page</p>", 200}, {"/?case=error", "Internal Server Error\n", 500}, {"/?case=limit", "Internal Server Error\n", 500}, {"/events/7", "", 403}} {
		res, err := client.Get(base + tc.path)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(res.Body)
		res.Body.Close()
		if err != nil || res.StatusCode != tc.status || string(body) != tc.body || res.Header.Get("X-Outer") != "yes" {
			t.Fatalf("GET %s: %d %q, %v", tc.path, res.StatusCode, body, err)
		}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/events/7", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Example-Access", "allowed")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(res.Body).ReadString('\n')
	if err != nil || line != "7\n" || res.Header.Get("X-GoDj-Policy") != "checked" || res.Header.Get("X-Outer") != "yes" {
		res.Body.Close()
		t.Fatalf("direct stream %q %v %v", line, err, res.Header)
	}
	res.Body.Close()
	cancel()
	if err := receive(t, result); err != nil {
		t.Fatal(err)
	}
}
