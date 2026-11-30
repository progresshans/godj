package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/progresshans/godj/examples/helpdesk"
)

// Serve the independently installed client on this fixture's origin. Requests
// to the API still go through the application's real session and permission checks.
func browserClientHandler(app http.Handler, api *helpdesk.API, directory string) (http.Handler, error) {
	if directory == "" {
		return app, nil
	}
	document, err := api.OpenAPI()
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(filepath.Join(directory, "openapi.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	_, writeErr := file.Write(document.Bytes())
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /_browser_client/{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		_, _ = io.WriteString(w, `<!doctype html><html lang="en"><meta charset="utf-8"><title>Helpdesk client</title><script defer src="consumer.js"></script></html>`)
	})
	mux.HandleFunc("GET /_browser_client/consumer.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		http.ServeFile(w, r, filepath.Join(directory, "consumer.js"))
	})
	mux.Handle("/", app)
	return mux, nil
}
