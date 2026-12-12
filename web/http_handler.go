package web

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

// HTTPHandler admits a standard handler through a normal GoDj route. GoDj
// middleware and route guards may reject or replace the response before this
// handler starts. The transport request exposes converted parameters through
// PathValue and incoming trailers after the body reaches EOF. Once admitted
// the handler owns the actual writer, including flush and status. Multipart
// files first parsed by the handler are released when it returns or panics.
func HTTPHandler(handler http.Handler) Handler {
	if nilHTTPValue(handler) {
		return nil
	}
	return func(*Request) (Response, error) {
		return Response{valid: true, direct: handler}, nil
	}
}

// RenderHTML renders a component with the request context and configured
// buffer limit. Nothing is published if rendering fails or is interrupted.
func (r *Request) RenderHTML(status int, render func(context.Context, io.Writer) error) (Response, error) {
	return r.RenderHTMLWithin(status, 0, render)
}

// RenderHTMLWithin applies a narrower page-specific byte limit. Zero uses
// the application's maximum; callers cannot raise that maximum.
func (r *Request) RenderHTMLWithin(status int, limit int64, render func(context.Context, io.Writer) error) (Response, error) {
	if r == nil || !r.active.Load() || render == nil || limit < 0 {
		return Response{}, &Error{Code: CodeInvalidRequest, Detail: "render requires an active request and a component"}
	}
	ctx := r.Context()
	if limit == 0 || limit > r.maxResponseBytes {
		limit = r.maxResponseBytes
	}
	output := renderBuffer{ctx: ctx, remaining: limit}
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	if err := render(ctx, &output); err != nil {
		return Response{}, err
	}
	if output.err != nil {
		return Response{}, output.err
	}
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	return HTML(status, output.buf.Bytes())
}

type renderBuffer struct {
	ctx       context.Context
	buf       bytes.Buffer
	remaining int64
	err       error
}

func (out *renderBuffer) Write(data []byte) (int, error) {
	if out.err == nil {
		out.err = out.ctx.Err()
	}
	if out.err == nil && int64(len(data)) > out.remaining {
		out.err = &Error{Code: CodeResponseTooLarge, Field: "body", Detail: "rendered HTML exceeds the configured limit"}
	}
	if out.err != nil {
		return 0, out.err
	}
	n, err := out.buf.Write(data)
	out.remaining -= int64(n)
	return n, err
}
