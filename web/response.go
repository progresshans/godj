package web

import (
	"net/http"
	"strings"
)

// Response is an immutable HTTP response description. A streaming description
// opens a fresh owned reader only after the complete handler/middleware chain
// succeeds. Its opaque opener must be safe for the response's intended reuse.
type Response struct {
	status       int
	header       http.Header
	body         []byte
	stream       *streamSpec
	direct       http.Handler
	valid        bool
	routingError ErrorCode
}

// NewResponse validates and snapshots an HTTP response.
func NewResponse(status int, header http.Header, body []byte) (Response, error) {
	if status < 200 || status > 599 {
		return Response{}, &Error{Code: CodeInvalidResponse, Field: "status", Detail: "status must be between 200 and 599"}
	}
	if (status == http.StatusNoContent || status == http.StatusNotModified) && len(body) != 0 {
		return Response{}, &Error{Code: CodeInvalidResponse, Field: "body", Detail: "status does not permit a response body"}
	}
	if err := validateResponseHeaders(header); err != nil {
		return Response{}, err
	}
	return Response{
		status: status,
		header: header.Clone(),
		body:   append([]byte(nil), body...),
		valid:  true,
	}, nil
}

// WithHeaders replaces the headers with a validated snapshot, preserving the
// immutable body, status and routing origin. A zero Response cannot be derived.
func (r Response) WithHeaders(header http.Header) (Response, error) {
	if !r.valid {
		return Response{}, &Error{Code: CodeInvalidResponse, Detail: "cannot derive headers from a zero or invalid response"}
	}
	if err := validateResponseHeaders(header); err != nil {
		return Response{}, err
	}
	if r.stream != nil {
		if err := validateStreamHeaders(header); err != nil {
			return Response{}, err
		}
		if r.stream.fileName != "" {
			if err := validateFileHeaders(header); err != nil {
				return Response{}, err
			}
		}
	}
	r.header = header.Clone()
	return r, nil
}

func validateResponseHeaders(header http.Header) error {
	for name, values := range header {
		if !validHeaderName(name) {
			return &Error{Code: CodeInvalidResponse, Field: "header", Detail: "header name is not a valid ASCII HTTP token"}
		}
		for _, value := range values {
			if !validHeaderValue(value) {
				return &Error{Code: CodeInvalidResponse, Field: "header", Detail: "header value contains a line break or invalid control byte"}
			}
		}
	}
	return nil
}

// HTML creates a UTF-8 HTML response from already-rendered bytes.
func HTML(status int, body []byte) (Response, error) {
	return responseWithContentType(status, "text/html; charset=utf-8", body)
}

func responseWithContentType(status int, contentType string, body []byte) (Response, error) {
	header := make(http.Header)
	header.Set("Content-Type", contentType)
	return NewResponse(status, header, body)
}

// Status returns the response status code. A delegated HTTP handler chooses
// its own status on the real writer and reports zero before it runs.
func (r Response) Status() int {
	return r.status
}

// Header returns an independent header copy.
func (r Response) Header() http.Header {
	return r.header.Clone()
}

// Body returns an independent buffered body. Streaming content cannot be read
// through this accessor: it would perform I/O and consume an owned resource.
func (r Response) Body() ([]byte, error) {
	if !r.valid {
		return nil, &Error{Code: CodeInvalidResponse, Detail: "response is zero or invalid"}
	}
	if r.stream != nil || r.direct != nil {
		return nil, &Error{Code: CodeBodyNotBuffered, Field: "body", Detail: "streaming response has no buffered body"}
	}
	return append([]byte(nil), r.body...), nil
}

func (r Response) Streaming() bool { return r.stream != nil }

// RoutingError reports a response produced directly by the Web router before
// an application handler ran. NewResponse cannot forge this origin marker;
// higher representation layers may therefore convert only lower routing
// failures without inspecting mutable-looking headers or body bytes.
func RoutingError(response Response) (ErrorCode, bool) {
	switch response.routingError {
	case CodeRouteNotFound, CodeMethodNotAllowed:
		return response.routingError, true
	default:
		return "", false
	}
}

func (r Response) validate(maxBytes int64) error {
	if !r.valid {
		return &Error{Code: CodeInvalidResponse, Detail: "handler returned a zero or invalid response"}
	}
	if int64(len(r.body)) > maxBytes {
		return &Error{Code: CodeResponseTooLarge, Field: "body", Detail: "buffered response exceeds the configured limit"}
	}
	return nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' ||
			strings.ContainsRune("!#$%&'*+-.^_`|~", rune(character)) {
			continue
		}
		return false
	}
	return true
}

func validHeaderValue(value string) bool {
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character == '\t' || character >= 0x20 && character != 0x7f {
			continue
		}
		return false
	}
	return true
}
