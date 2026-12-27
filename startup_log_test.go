package ghost

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ginject"
)

type recordingExternalLogger struct {
	mu    sync.Mutex
	lines []string
}

func (t *recordingExternalLogger) IsEnabled(logging.LogLevel) bool { return true }

func (t *recordingExternalLogger) Log(level logging.LogLevel, format string, args ...any) {
	t.mu.Lock()
	t.lines = append(t.lines, fmt.Sprintf("[%s] %s", level, fmt.Sprintf(format, args...)))
	t.mu.Unlock()
}

func (t *recordingExternalLogger) Information(format string, args ...any) {
	t.Log(logging.INFORMATION, format, args...)
}

func (t *recordingExternalLogger) Warning(format string, args ...any) {
	t.Log(logging.WARNING, format, args...)
}

func (t *recordingExternalLogger) Debug(format string, args ...any) {
	t.Log(logging.DEBUG, format, args...)
}

func (t *recordingExternalLogger) Error(format string, args ...any) {
	t.Log(logging.ERROR, format, args...)
}

func (t *recordingExternalLogger) LogCore(typ core.Type, level logging.LogLevel, format string, args ...any) {
	if typ != nil {
		format = typ.FullName() + " - " + format
	}
	t.Log(level, format, args...)
}

func (t *recordingExternalLogger) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return strings.Join(t.lines, "\n")
}

func captureStdout(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = writer
	output := &bytes.Buffer{}
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(output, reader)
		close(done)
	}()
	var once sync.Once
	stop := func() {
		once.Do(func() {
			os.Stdout = old
			_ = writer.Close()
			<-done
			_ = reader.Close()
		})
	}
	t.Cleanup(stop)
	return output, stop
}

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestStartupLogsRemainSynchronousWhenILoggerIsReplaced(t *testing.T) {
	output, stopCapture := captureStdout(t)
	defer stopCapture()

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()

	root := t.TempDir()
	config := fmt.Sprintf(`{
  "Logging": {"LogLevel": "INFORMATION"},
  "Server": {
    "Hosts": [{"Scheme": "http", "Address": "127.0.0.1", "Port": %d}],
    "Certificate": {"Cert": "", "Key": ""}
  }
}`, port)
	if err := os.WriteFile(filepath.Join(root, "app.dev.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	external := &recordingExternalLogger{}
	builder := core.New[*WebHostBuilder]("startup-log-test", root)
	builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
		services.ReplaceByFactory(core.TypeOf[logging.ILogger](), func(core.IServiceProvider) any {
			return external
		}, ginject.Singleton)
	}).Configure(func(app http.IApplicationBuilder, _ IWebHostBuilderContext) {
		app.Run(func(ctx http.IHttpContext) threading.Task {
			return ctx.Response().CompleteAsync()
		})
	})

	host := builder.Build().(*WebHost)
	if got := ginject.GetRequiredService[logging.ILogger](host.Services()); got != external {
		t.Fatalf("resolved ILogger = %T, want external logger", got)
	}

	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	if !waitTask(t, host.StopAsync(nil)) {
		t.Fatal("host did not stop")
	}
	runTask.Wait()
	stopCapture()

	logs := ansiEscape.ReplaceAllString(output.String(), "")
	t.Logf("startup logs:\n%s", logs)

	markers := []string{
		"framework now starting...",
		"initialize configuration - ok",
		"initialize application dependency services - ok",
		"build application - ok",
		"hosting environment: development",
		"now listening on:",
	}
	previous := -1
	for _, marker := range markers {
		index := strings.Index(logs, marker)
		if index < 0 {
			t.Fatalf("startup log is missing %q:\n%s", marker, logs)
		}
		if index <= previous {
			t.Fatalf("startup log order broke at %q:\n%s", marker, logs)
		}
		previous = index
	}

	externalLogs := external.String()
	for _, marker := range []string{
		"framework now starting...",
		"hosting environment: development",
		"now listening on:",
	} {
		if strings.Contains(externalLogs, marker) {
			t.Fatalf("bootstrap log %q was sent to replaced ILogger:\n%s", marker, externalLogs)
		}
	}
}
