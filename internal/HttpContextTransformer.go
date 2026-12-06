package internal

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http/pprof"
	"strconv"
	"sync"
	"sync/atomic"
)
import std "net/http"
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

type response struct {
	w                http.IHttpResponse
	s                features.IHttpHijackFeature
	h                atomic.Bool
	_headers         sync.Mutex
	_header          std.Header
	_headerCommitted bool
}

func (t *response) Header() std.Header {
	if t.h.Load() {
		panic("cannot access headers of a hijacked connection")
	}
	t._headers.Lock()
	defer t._headers.Unlock()
	if t._header == nil {
		t._header = std.Header(t.w.Headers().Store().Get())
	}
	return t._header
}

func (t *response) commitHeaders() {
	t._headers.Lock()
	defer t._headers.Unlock()
	if t._header == nil || t._headerCommitted {
		return
	}
	t.w.Headers().Store().Set(map[string][]string(t._header))
	t._headerCommitted = true
}

func (t *response) Write(p []byte) (n int, err error) {
	if t.h.Load() {
		panic("cannot write hijacked stream")
	}
	t.commitHeaders()
	if !t.w.HasStarted() {
		t.w.StartAsync(nil).Wait()
	}
	return t.w.WriteBody(p)
}

func (t *response) WriteHeader(statusCode int) {
	if t.h.Load() {
		panic("cannot write headers to a hijacked connection")
	}
	if statusCode < 100 || statusCode > 999 {
		panic("invalid HTTP status code")
	}
	if t.w.HasStarted() {
		return
	}
	t.w.StatusCode().Set(statusCode)
	t.commitHeaders()
}
func (t *response) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if t.s == nil {
		return nil, nil, errors.New("HTTP hijacking is not supported")
	}
	if t.h.Swap(true) {
		return nil, nil, errors.New("hijacked already")
	}
	connection, readWriter, err := t.s.Hijack()
	if err != nil {
		t.h.Store(false)
	}
	return connection, readWriter, err
}

// ToStd converts an IHttpContext request to a standard library request and
// delegates response handling to handler.
func ToStd(ctx http.IHttpContext, handler std.HandlerFunc) threading.Task {
	if ctx == nil {
		panic("HTTP context cannot be nil")
	}
	if handler == nil {
		panic("HTTP handler cannot be nil")
	}
	responseFeature, ok := ctx.Features().Get(core.TypeOf[features.IHttpResponseFeature]()).(features.IHttpResponseFeature)
	if !ok || responseFeature == nil {
		panic("HTTP response feature is not available")
	}
	req := responseFeature.RequestFeature()
	if req == nil {
		panic("HTTP request feature is not available")
	}
	requestURL := req.Url().Get()
	if requestURL == nil {
		panic("HTTP request URL is not available")
	}
	urlCopy := *requestURL
	if urlCopy.Scheme == "" {
		urlCopy.Scheme = req.Scheme().Get()
	}
	if urlCopy.Host == "" {
		urlCopy.Host = req.Host().Get()
	}

	headerFeature := req.Headers().Get()
	headers := make(map[string][]string)
	transferEncoding := []string(nil)
	if headerFeature != nil {
		headers = headerFeature.Store().Get()
		transferEncoding = headerFeature.TransferEncoding().Get()
	}
	if headers == nil {
		headers = make(map[string][]string)
	}
	var body io.ReadCloser = std.NoBody
	if stream := req.Body().Get(); stream != nil {
		body = stream
	}
	r := &std.Request{
		Method:           string(req.Method().Get()),
		URL:              &urlCopy,
		Proto:            req.Protocol().Get(),
		ProtoMinor:       req.ProtoMinor().Get(),
		ProtoMajor:       req.ProtoMajor().Get(),
		Header:           headers,
		Body:             body,
		ContentLength:    ctx.Request().ContentLength().Get(),
		TransferEncoding: transferEncoding,
		Host:             req.Host().Get(),
		RemoteAddr:       remoteAddress(ctx),
		RequestURI:       urlCopy.RequestURI(),
	}
	r, releaseContext := bindStdRequestContext(r, ctx.RequestAborted().Get())
	defer releaseContext()
	hijackFeature, _ := req.Stream().Get().(features.IHttpHijackFeature)
	standardResponse := &response{w: ctx.Response(), s: hijackFeature}
	handler.ServeHTTP(standardResponse, r)
	if standardResponse.h.Load() {
		return threading.CompletedTask()
	}
	standardResponse.commitHeaders()
	return ctx.Response().CompleteAsync()
}

// bindStdRequestContext 将框架请求取消信号桥接到标准库请求 context。
// 返回的清理函数会注销取消回调并释放派生 context，必须由调用方在请求结束时调用。
func bindStdRequestContext(request *std.Request, requestAborted *threading.CancellationToken) (*std.Request, func()) {
	requestContext, cancel := context.WithCancel(request.Context())
	bound := request.WithContext(requestContext)
	unregister := func() {}
	if requestAborted != nil {
		unregister = requestAborted.RegisterDisposable(func([]any) {
			cancel()
		})
	}
	var once sync.Once
	release := func() {
		once.Do(func() {
			unregister()
			cancel()
		})
	}
	return bound, release
}

// UseDebugProfile registers the standard library pprof endpoints on app.
func UseDebugProfile(app http.IApplicationBuilder) {
	if app == nil {
		panic("application builder cannot be nil")
	}
	app.Map("/debug/pprof", func(scope http.IApplicationBuilder) {
		scope.Map("/cmdline", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return ToStd(context, pprof.Cmdline)
			})
		})
		scope.Map("/profile", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return ToStd(context, pprof.Profile)
			})
		})
		scope.Map("/symbol", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return ToStd(context, pprof.Symbol)
			})
		})
		scope.Map("/trace", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return ToStd(context, pprof.Trace)
			})
		})
		scope.Map("/", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				return ToStd(context, pprof.Index)
			})
		})
	})
}

func remoteAddress(ctx http.IHttpContext) string {
	connection := ctx.Connection()
	if connection == nil {
		return ""
	}
	address := connection.RemoteIpAddress().Get()
	if address == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(address); err == nil {
		return address
	}
	port := connection.RemotePort().Get()
	if port <= 0 {
		return address
	}
	return net.JoinHostPort(address, strconv.Itoa(port))
}
