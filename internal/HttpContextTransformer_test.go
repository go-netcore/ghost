package internal

import (
	"bufio"
	"context"
	"errors"
	"net"
	std "net/http"
	"testing"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/cookie"
	"github.com/go-netcore/abs/http/header"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

func TestBindStdRequestContextCancelsWhenRequestAborts(t *testing.T) {
	request, err := std.NewRequest(std.MethodGet, "http://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}
	source := threading.NewCancellationTokenSource()
	defer source.Dispose()

	bound, release := bindStdRequestContext(request, source.Token())
	defer release()
	if err := bound.Context().Err(); err != nil {
		t.Fatalf("request context canceled before abort: %v", err)
	}

	source.Cancel()
	if !errors.Is(bound.Context().Err(), context.Canceled) {
		t.Fatalf("request context error = %v, want context.Canceled", bound.Context().Err())
	}
}

func TestBindStdRequestContextReleaseCancelsAndIsIdempotent(t *testing.T) {
	request, err := std.NewRequest(std.MethodGet, "http://localhost/", nil)
	if err != nil {
		t.Fatal(err)
	}

	bound, release := bindStdRequestContext(request, nil)
	release()
	release()
	if !errors.Is(bound.Context().Err(), context.Canceled) {
		t.Fatalf("released request context error = %v, want context.Canceled", bound.Context().Err())
	}
}

type testHTTPResponse struct {
	status  int
	started bool
	headers *header.DefaultHeader
	body    []byte
}

func newTestHTTPResponse() *testHTTPResponse {
	return &testHTTPResponse{status: 200, headers: header.NewDefaultHeader()}
}

func (t *testHTTPResponse) StatusCode() core.Property[int] {
	return core.PropertyFactory(func() int { return t.status }, func(status int) { t.status = status })
}
func (t *testHTTPResponse) Headers() header.IHeader { return t.headers }
func (t *testHTTPResponse) WriteBody(p []byte) (int, error) {
	t.body = append(t.body, p...)
	return len(p), nil
}
func (t *testHTTPResponse) BodyWriter() http.IBodyWriter { return nil }
func (t *testHTTPResponse) ContentLength() core.Property[int64] {
	return core.PropertyFactory(func() int64 { return 0 }, func(int64) {})
}
func (t *testHTTPResponse) ContentType() core.Property[string] {
	return core.PropertyFactory(func() string { return "" }, func(string) {})
}
func (t *testHTTPResponse) Cookies() cookie.IResponseCookies { return nil }
func (t *testHTTPResponse) StartAsync(*threading.CancellationToken) threading.Task {
	t.started = true
	return threading.CompletedTask()
}
func (t *testHTTPResponse) Redirect(string, bool) {}
func (t *testHTTPResponse) WriteAsync(string, string, string, *threading.CancellationToken) threading.Task {
	return threading.CompletedTask()
}
func (t *testHTTPResponse) CompleteAsync() threading.Task             { return threading.CompletedTask() }
func (t *testHTTPResponse) HasStarted() bool                          { return t.started }
func (t *testHTTPResponse) Request() http.IHttpRequest                { return nil }
func (t *testHTTPResponse) OnStarting(func(any) threading.Task, any)  {}
func (t *testHTTPResponse) OnCompleted(func(any) threading.Task, any) {}

type testHijackFeature struct {
	aborts  int
	hijacks int
}

func (t *testHijackFeature) Abort() { t.aborts++ }
func (t *testHijackFeature) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	t.hijacks++
	return nil, nil, nil
}

func TestResponseWriteHeaderSemantics(t *testing.T) {
	response := &response{w: newTestHTTPResponse()}
	response.WriteHeader(201)
	if got := response.w.StatusCode().Get(); got != 201 {
		t.Fatalf("status code = %d, want 201", got)
	}
	if _, err := response.Write([]byte("body")); err != nil {
		t.Fatal(err)
	}
	response.WriteHeader(202)
	if got := response.w.StatusCode().Get(); got != 201 {
		t.Fatalf("status code changed after response started: %d", got)
	}
}

func TestResponseWriteHeaderRejectsInvalidStatus(t *testing.T) {
	response := &response{w: newTestHTTPResponse()}
	defer func() {
		if recover() == nil {
			t.Fatal("invalid status code did not panic")
		}
	}()
	response.WriteHeader(99)
}

func TestResponseHeaderWritesBackToFramework(t *testing.T) {
	frameworkResponse := newTestHTTPResponse()
	frameworkResponse.headers.Set("X-Existing", "value")
	standardResponse := &response{w: frameworkResponse}

	standardResponse.Header().Set("X-New", "written")
	delete(standardResponse.Header(), "X-Existing")
	standardResponse.WriteHeader(201)

	if got := frameworkResponse.headers.Get("X-New"); got != "written" {
		t.Fatalf("committed header = %q, want written", got)
	}
	if frameworkResponse.headers.ContainsKey("X-Existing") {
		t.Fatal("deleted header was not removed from the framework response")
	}

	standardResponse.Header().Set("X-Late", "ignored")
	standardResponse.commitHeaders()
	if frameworkResponse.headers.ContainsKey("X-Late") {
		t.Fatal("header changed after WriteHeader was committed")
	}
}

func TestResponseHijackDoesNotAbortConnection(t *testing.T) {
	hijack := &testHijackFeature{}
	response := &response{w: newTestHTTPResponse(), s: hijack}
	if _, _, err := response.Hijack(); err != nil {
		t.Fatal(err)
	}
	if hijack.aborts != 0 {
		t.Fatalf("Hijack aborted the connection %d times", hijack.aborts)
	}
	if hijack.hijacks != 1 {
		t.Fatalf("Hijack call count = %d, want 1", hijack.hijacks)
	}
}
