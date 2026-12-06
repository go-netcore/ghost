package internal

import _ "unsafe"
import (
	"bufio"
	"errors"
	"net"
	"net/http/pprof"
	"sync/atomic"
)
import std "net/http"
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

type response struct {
	w http.IHttpResponse
	s features.IHttpHijackFeature
	h	atomic.Bool
}

func (t *response) Header() std.Header {
	return t.w.Headers().Store().Get()
}

func (t *response) Write(p []byte) (n int, err error) {
	if t.h.Load() { panic("cannot write hijacked stream")}
	if !t.w.HasStarted() {
		t.w.StartAsync(nil).Wait()
	}
	return t.w.WriteBody(p)
}

func (t *response) WriteHeader(statusCode int) {
	if t.h.Load() { panic("cannot read hijacked stream")}
	t.w.StatusCode().Set(statusCode)
}
func (t *response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if t.h.Swap(true) { return nil, nil, errors.New("hijacked already")}
	t.s.Abort()
	return t.s.Hijack()
}

//go:linkname __to_std github.com/go-netcore/ghost.ToStd
func __to_std(ctx http.IHttpContext, handler std.HandlerFunc) threading.Task {
	res := ctx.Features().Get(core.TypeOf[features.IHttpResponseFeature]()).(features.IHttpResponseFeature)
	req := res.RequestFeature()

	r := &std.Request{
		Method:           string(req.Method().Get()),
		URL:              req.Url().Get(),
		Proto:            req.Protocol().Get(),
		ProtoMinor:       req.ProtoMinor().Get(),
		ProtoMajor:       req.ProtoMajor().Get(),
		Header:           req.Headers().Get().Store().Get(),
		Body:             req.Body().Get(),
		ContentLength:    ctx.Request().ContentLength().Get(),
		TransferEncoding: req.Headers().Get().TransferEncoding().Get(),
		Host:             req.Host().Get(),
		RemoteAddr:       ctx.Connection().RemoteIpAddress().Get(),
		RequestURI:       req.Url().Get().RequestURI(),
	}
	rs := req.Stream().Get().(features.IHttpHijackFeature)
	handler.ServeHTTP(&response{ w: ctx.Response(),  s: rs }, r)
	return ctx.Response().CompleteAsync()
}

//go:linkname __debug_pprof github.com/go-netcore/ghost.__use_debug_profile
func __debug_pprof(app http.IApplicationBuilder) {
	app.Map("/debug/pprof", func(scope http.IApplicationBuilder) {
		scope.UseAsync(func(context http.IHttpContext, next http.RequestHandler) threading.Task {
			context.Response().Headers().Set(header.TransferEncoding, "chunked")
			context.Response().Headers().Set(header.Trailer, "chunked")
			return next(context)
		})
		scope.Map("/cmdline", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return __to_std(context, pprof.Cmdline)
			})
		})
		scope.Map("/profile", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return __to_std(context, pprof.Profile)
			})
		})
		scope.Map("/symbol", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return __to_std(context, pprof.Symbol)
			})
		})
		scope.Map("/trace", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return __to_std(context, pprof.Trace)
			})
		})
		scope.Map("/", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return __to_std(context, pprof.Index)
			})
		})
	})
}

