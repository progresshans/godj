package web

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/progresshans/godj/internal/httplanguage"
	"github.com/progresshans/godj/settings"
)

// Application is an immutable, concurrent-safe HTTP application.
type Application struct {
	settings         settings.Settings
	router           router
	handler          Handler
	logger           *slog.Logger
	maxResponseBytes int64
	maxStreamBytes   int64
	middlewareCount  int
}

// NewApplication constructs and validates a complete HTTP application at startup.
func NewApplication(config Config) (*Application, error) {
	if config.Settings.ProjectName() == "" {
		return nil, &Error{Code: CodeInvalidConfig, Field: "settings", Detail: "settings are zero or invalid"}
	}
	maxResponseBytes := config.MaxResponseBytes
	if maxResponseBytes == 0 {
		maxResponseBytes = DefaultMaxResponseBytes
	}
	if maxResponseBytes < 0 {
		return nil, &Error{Code: CodeInvalidConfig, Field: "max_response_bytes", Detail: "limit must be positive"}
	}
	maxStreamBytes := config.MaxStreamBytes
	if maxStreamBytes == 0 {
		maxStreamBytes = DefaultMaxStreamBytes
	}
	if maxStreamBytes < 0 {
		return nil, &Error{Code: CodeInvalidConfig, Field: "max_stream_bytes", Detail: "limit must be positive"}
	}
	if len(config.Routes) > maximumRoutes {
		return nil, &Error{Code: CodeInvalidRoute, Field: "routes", Detail: "route count exceeds the application limit"}
	}
	routes := append([]Route(nil), config.Routes...)
	configuredRouter, err := newRouter(config.Settings.Apps(), routes)
	if err != nil {
		return nil, err
	}
	logger := config.Logger
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	application := &Application{
		settings:         config.Settings,
		router:           configuredRouter,
		logger:           logger,
		maxResponseBytes: maxResponseBytes,
		maxStreamBytes:   maxStreamBytes,
		middlewareCount:  len(config.Middleware),
	}
	application.handler, err = applyMiddleware(application.dispatch, append([]Middleware(nil), config.Middleware...))
	if err != nil {
		return nil, err
	}
	return application, nil
}

// Reverse resolves a namespaced route that requires no arguments without
// request state. Parameterized routes return CodeReverseArguments.
func (a *Application) Reverse(name string) (string, error) {
	if a == nil {
		return "", &Error{Code: CodeInvalidConfig, Detail: "application is nil"}
	}
	return a.router.reverse(name, nil)
}

// ReverseWith resolves a namespaced route with closed typed arguments without
// request state.
func (a *Application) ReverseWith(name string, arguments ...ReverseArgument) (string, error) {
	if a == nil {
		return "", &Error{Code: CodeInvalidConfig, Detail: "application is nil"}
	}
	return a.router.reverse(name, arguments)
}

// ServeHTTP runs the handler chain and writes buffered content or opens its
// finite stream. An admitted standard handler serves the transport request
// directly. Pre-header GoDj failures produce a fixed 500. A later stream
// failure aborts the transport.
func (a *Application) ServeHTTP(writer http.ResponseWriter, rawRequest *http.Request) {
	if a == nil || writer == nil || rawRequest == nil {
		return
	}
	request := newRequest(rawRequest, a.settings, a.router.reverse, a.middlewareCount)
	request.maxResponseBytes = a.maxResponseBytes
	response, err := a.execute(request)
	if err == nil {
		err = response.validate(a.maxResponseBytes)
	}
	if err == nil && response.direct != nil {
		defer a.releaseRequest(request, rawRequest)
		// The transport updates this request's trailers as its body reaches EOF.
		// A form parsed by outer middleware remains that caller's responsibility.
		previousForm := rawRequest.MultipartForm
		defer func() {
			if form := rawRequest.MultipartForm; form != nil && form != previousForm {
				if err := form.RemoveAll(); err != nil {
					a.logger.ErrorContext(logContext(rawRequest), "web upload cleanup failed", "route", request.routeName, "error", err)
				}
			}
		}()
		for _, p := range request.parameters {
			value := p.stringValue
			if p.kind == routeParameterInt64 {
				value = strconv.FormatInt(p.integerValue, 10)
			}
			rawRequest.SetPathValue(p.name, value)
		}
		copyResponseHeaders(rawRequest.Context(), writer.Header(), response.header)
		response.direct.ServeHTTP(writer, rawRequest)
		return
	}
	a.releaseRequest(request, rawRequest)
	if err == nil && response.stream != nil {
		committed, streamErr, closeErr := writeStream(rawRequest.Context(), writer, response, rawRequest, a.maxStreamBytes)
		if closeErr != nil {
			a.logger.ErrorContext(logContext(rawRequest), "web stream cleanup failed", "route", request.routeName, "error", closeErr)
		}
		if streamErr == nil {
			return
		}
		err = streamErr
		if committed {
			a.logger.ErrorContext(logContext(rawRequest), "web stream failed", "route", request.routeName, "error", err)
			panic(http.ErrAbortHandler)
		}
		if errors.Is(streamErr, errStoredFileMissing) {
			response = plainText(http.StatusNotFound, "Not Found\n")
			response.header.Set("Cache-Control", "no-store")
			response.header.Set("X-Content-Type-Options", "nosniff")
			err = nil
		}
	}
	if err != nil {
		a.logger.ErrorContext(logContext(rawRequest), "web request failed", "method", rawRequest.Method, "route", request.routeName, "error", err)
		response = plainText(http.StatusInternalServerError, "Internal Server Error\n")
		response.header.Set("Cache-Control", "no-store")
		response.header.Set("Referrer-Policy", "no-referrer")
	}
	writeResponse(writer, response, rawRequest)
}

func (a *Application) releaseRequest(request *Request, raw *http.Request) {
	if err := request.release(); err != nil {
		a.logger.ErrorContext(logContext(raw), "web upload cleanup failed", "route", request.routeName, "error", err)
	}
}

func (a *Application) execute(request *Request) (response Response, err error) {
	defer func() {
		if recover() != nil {
			response = Response{}
			err = &Error{Code: CodeHandlerFailure, Detail: "handler panicked"}
		}
	}()
	response, err = a.handler(request)
	if request.middlewareViolated() {
		return Response{}, &Error{Code: CodeMiddlewareViolation, Detail: "middleware invoked its downstream handler more than once"}
	}
	return response, err
}

func (a *Application) dispatch(request *Request) (Response, error) {
	if request == nil || request.HTTP() == nil {
		return Response{}, &Error{Code: CodeInvalidRequest, Detail: "request is nil or outside its lifetime"}
	}
	match := a.router.match(request.Method(), request.HTTP())
	switch match.code {
	case "":
		request.routeName = match.route.Name
		request.setRouteParameters(match.parameters)
		return match.route.Handler(request)
	case CodeRouteNotFound:
		response := plainText(http.StatusNotFound, "Not Found\n")
		response.routingError = CodeRouteNotFound
		return response, nil
	case CodeMethodNotAllowed:
		return methodNotAllowedResponse(match.allow), nil
	default:
		return Response{}, &Error{Code: CodeHandlerFailure, Detail: "router returned an unknown match state"}
	}
}

func copyResponseHeaders(ctx context.Context, header, source http.Header) {
	defaultTag, negotiated := httplanguage.Default(ctx)
	replaceDefault := httplanguage.Owns(defaultTag, header)
	for name, values := range source {
		field := http.CanonicalHeaderKey(name)
		switch field {
		case "Content-Language":
			if len(values) == 0 {
				continue
			}
			// Only a provisional middleware default yields to the
			// representation. Independently authored audiences are additive.
			if replaceDefault {
				header.Del(name)
				replaceDefault = false
			} else if slices.Equal(header.Values(name), values) {
				continue
			}
		case "Vary":
			if negotiated {
				httplanguage.AddVary(header, values...)
				continue
			}
		}
		for _, value := range values {
			if negotiated && field == "Cache-Control" && strings.EqualFold(strings.TrimSpace(value), "no-store") {
				httplanguage.AddNoStore(header)
				continue
			}
			header.Add(name, value)
		}
	}
}

func writeResponse(writer http.ResponseWriter, response Response, request *http.Request) {
	header := writer.Header()
	copyResponseHeaders(request.Context(), header, response.header)
	if response.status == http.StatusNoContent || response.status == http.StatusNotModified {
		header.Del("Content-Length")
	} else {
		header.Set("Content-Length", strconv.Itoa(len(response.body)))
	}
	writer.WriteHeader(response.status)
	if request.Method != http.MethodHead {
		_, _ = writer.Write(response.body)
	}
}

func plainText(status int, body string) Response {
	header := make(http.Header)
	header.Set("Content-Type", "text/plain; charset=utf-8")
	response, _ := NewResponse(status, header, []byte(body))
	return response
}

func logContext(request *http.Request) context.Context {
	if request == nil || request.Context() == nil || request.Context().Err() != nil {
		return context.Background()
	}
	return request.Context()
}

func invalidServerField(field, detail string, cause error) error {
	return &Error{Code: CodeServerState, Field: field, Detail: detail, Cause: cause}
}
