package ghost

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/server"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/collection"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ghost/applicationKeys"
	"github.com/go-netcore/ginject"
)

type testAddressesFeature struct {
	addresses collection.List[server.AddressString]
	prefer    atomic.Bool
}

func (t *testAddressesFeature) Addresses() collection.IList[server.AddressString] {
	return &t.addresses
}

func (t *testAddressesFeature) PreferHostingUrls() core.Property[bool] {
	return core.PropertyFactory(t.prefer.Load, t.prefer.Store)
}

type testServer struct {
	features  features.IFeatureCollection
	starts    atomic.Int32
	stops     atomic.Int32
	startTask threading.Task
	stopTask  func(*threading.CancellationToken) threading.Task
	onStart   func()
	onStop    func(*threading.CancellationToken)
}

func newTestServer() *testServer {
	featureCollection := core.New[*features.FeatureCollection]()
	features.Set[server.IServerAddressesFeature](&testAddressesFeature{}, featureCollection)
	return &testServer{features: featureCollection}
}

func (t *testServer) Features() features.IFeatureCollection {
	return t.features
}

func (t *testServer) StartAsync(_ http.IHttpApplication, cancellationToken *threading.CancellationToken) threading.Task {
	t.starts.Add(1)
	if t.onStart != nil {
		t.onStart()
	}
	if t.startTask != nil {
		return t.startTask
	}
	return threading.RunTask(func(...any) {
		if cancellationToken == nil {
			return
		}
		<-cancellationToken.Done()
	}, nil)
}

func (t *testServer) StopAsync(cancellationToken *threading.CancellationToken) threading.Task {
	t.stops.Add(1)
	if t.onStop != nil {
		t.onStop(cancellationToken)
	}
	if t.stopTask != nil {
		return t.stopTask(cancellationToken)
	}
	return threading.CompletedTask()
}

func newBuiltTestHost(t *testing.T, mutate func(*WebHostBuilder, *testServer)) (*WebHost, *testServer) {
	t.Helper()
	root := t.TempDir()
	content := `{
  "Logging": {"LogLevel": ""},
  "Server": {
    "Hosts": [{"Scheme": "http", "Address": "127.0.0.1", "Port": 18080}],
    "Certificate": {"Cert": "", "Key": ""}
  }
}`
	if err := os.WriteFile(filepath.Join(root, "app.dev.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeServer := newTestServer()
	builder := core.New[*WebHostBuilder]("ghost-test", root)
	builder.UseServer(func(IWebHostBuilderContext, core.IServiceProvider) server.IServer {
		return fakeServer
	}).Configure(func(app http.IApplicationBuilder, _ IWebHostBuilderContext) {
		app.Run(func(ctx http.IHttpContext) threading.Task {
			return ctx.Response().CompleteAsync()
		})
	})
	if mutate != nil {
		mutate(builder, fakeServer)
	}
	host, ok := builder.Build().(*WebHost)
	if !ok {
		t.Fatal("Build() did not return *WebHost")
	}
	return host, fakeServer
}

func TestWebHostBuilderBuildAppliesEnvironmentAndConfiguration(t *testing.T) {
	var environmentCallbacks atomic.Int32
	var serviceConfiguration any
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
		builder.ConfigureEnvironment(func(environment IWebHostEnvironment) {
			environmentCallbacks.Add(1)
			environment.ApplicationName().Set("configured-app")
			environment.WebRootPath().Set("public")
		}).ConfigureAppConfiguration(func(_ IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder) {
			configurationBuilder.SetProperty("customSetting", "custom-value")
		}).ConfigureServices(func(context IWebHostBuilderContext, _ ginject.IServiceCollection) {
			serviceConfiguration = context.Configuration().Get("customSetting")
		})
	})
	if environmentCallbacks.Load() != 1 {
		t.Fatalf("environment callback count = %d, want 1", environmentCallbacks.Load())
	}
	if serviceConfiguration != "custom-value" {
		t.Fatalf("ConfigureServices configuration = %v, want custom-value", serviceConfiguration)
	}
	if got := host._context.HostingEnvironment().ApplicationName().Get(); got != "configured-app" {
		t.Fatalf("application name = %q", got)
	}
	wantWebRoot := filepath.Join(host._context.HostingEnvironment().ContentRootPath().Get(), "public")
	if got := host._context.HostingEnvironment().WebRootPath().Get(); got != wantWebRoot {
		t.Fatalf("web root = %q, want %q", got, wantWebRoot)
	}
	options := ginject.GetRequiredService[logging.Options](host.Services())
	if options.LogLevel() != logging.INFORMATION {
		t.Fatalf("log level = %q, want %q", options.LogLevel(), logging.INFORMATION)
	}
}

func TestWebHostBuilderConfigureBanalityRegistersPointerOptions(t *testing.T) {
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
		builder.ConfigureBanality(func(_ IWebHostBuilderContext, options *server.Options) {
			options.MaxRequestBodySize().Set(2048)
		})
	})
	options := ginject.GetRequiredService[*server.Options](host.Services())
	if got := options.MaxRequestBodySize().Get(); got != 2048 {
		t.Fatalf("max request body size = %d, want 2048", got)
	}
}

func TestWebHostBuilderUsesProductionConfiguration(t *testing.T) {
	root := t.TempDir()
	content := `{
  "Logging": {"LogLevel": "DEBUG"},
  "Server": {"Hosts": [{"Scheme": "http", "Address": "127.0.0.1", "Port": 18081}]},
  "marker": "production-value"
}`
	if err := os.WriteFile(filepath.Join(root, "app.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	fakeServer := newTestServer()
	host := core.New[*WebHostBuilder]("production-test", root).
		ConfigureEnvironment(func(environment IWebHostEnvironment) {
			environment.EnvironmentName().Set("production")
		}).
		UseServer(func(IWebHostBuilderContext, core.IServiceProvider) server.IServer {
			return fakeServer
		}).
		Configure(func(http.IApplicationBuilder, IWebHostBuilderContext) {}).
		Build().(*WebHost)
	if got := host._context.Configuration().Get("marker"); got != "production-value" {
		t.Fatalf("production configuration marker = %v", got)
	}
	options := ginject.GetRequiredService[logging.Options](host.Services())
	if options.LogLevel() != logging.DEBUG {
		t.Fatalf("production log level = %q, want DEBUG", options.LogLevel())
	}
}

func TestWebHostBuilderConfigureLoggingOverridesFileSettings(t *testing.T) {
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
		builder.ConfigureLogging(func(options *logging.Options) {
			options.SetLevel(logging.WARNING)
		})
	})
	options := ginject.GetRequiredService[logging.Options](host.Services())
	if options.LogLevel() != logging.WARNING {
		t.Fatalf("configured log level = %q, want WARNING", options.LogLevel())
	}
}

func TestWebHostRunAndStopClosesLifecycle(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	runTask := host.RunAsync(nil)
	deadline := time.Now().Add(time.Second * 2)
	for !host._applicationLifetime.ApplicationStarted().IsCancel() {
		if time.Now().After(deadline) {
			t.Fatal("application did not start")
		}
		time.Sleep(time.Millisecond)
	}
	host.StopAsync(nil).Wait()
	runTask.Wait()
	if got := server.starts.Load(); got != 1 {
		t.Fatalf("server starts = %d, want 1", got)
	}
	if got := server.stops.Load(); got == 0 {
		t.Fatal("server was not stopped")
	}
	if !host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("application stopped token was not canceled")
	}
}

func TestWebHostRunAsyncPropagatesServerFailure(t *testing.T) {
	expected := errors.New("bind failed")
	host, _ := newBuiltTestHost(t, func(_ *WebHostBuilder, server *testServer) {
		server.startTask = threading.RunTaskWithError(func(...any) error {
			return expected
		}, nil)
	})
	runTask := host.RunAsync(nil)
	runTask.Wait()
	if err := threading.TaskErrorOf(runTask); !errors.Is(err, expected) {
		t.Fatalf("RunAsync error = %v", err)
	}
}

func TestWebHostRunBlocksUntilShutdown(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	runDone := make(chan struct{})
	go func() {
		host.Run()
		close(runDone)
	}()
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")

	select {
	case <-runDone:
		t.Fatal("Run returned before shutdown")
	default:
	}

	host.StopAsync(nil).Wait()
	select {
	case <-runDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after shutdown")
	}
	if got := server.starts.Load(); got != 1 {
		t.Fatalf("server starts = %d, want 1", got)
	}
	if got := server.stops.Load(); got == 0 {
		t.Fatal("server was not stopped")
	}
}

func TestWebHostRunReturnsAfterServerFailure(t *testing.T) {
	host, _ := newBuiltTestHost(t, func(_ *WebHostBuilder, server *testServer) {
		server.startTask = threading.RunTaskWithError(func(...any) error {
			return errors.New("bind failed")
		}, nil)
	})
	runDone := make(chan struct{})
	go func() {
		host.Run()
		close(runDone)
	}()
	select {
	case <-runDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after server failure")
	}
	if !host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("application stopped notification was not sent after server failure")
	}
}

func TestWebHostRejectsSecondRun(t *testing.T) {
	host, _ := newBuiltTestHost(t, nil)
	runTask := host.RunAsync(nil)
	defer func() {
		host.StopAsync(nil).Wait()
		runTask.Wait()
	}()
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Fatal("second RunAsync did not panic")
		}
	}()
	host.RunAsync(nil)
}

func TestWebHostBuilderUseUrlsValidation(t *testing.T) {
	valid := []string{
		"http://localhost:8080",
		"https://127.0.0.1:443",
		"http://[::1]:8080",
		"http://:8080",
	}
	for _, value := range valid {
		builder := core.New[*WebHostBuilder]()
		builder.UseUrls(value)
		if got := builder.GetSetting(applicationKeys.ServerUrlsKey); got != value {
			t.Fatalf("UseUrls(%q) setting = %q", value, got)
		}
	}
	invalid := []string{
		"",
		"ftp://localhost:21",
		"http://localhost",
		"http://localhost:70000",
		"http://localhost:8080/",
		"http://localhost:8080/path",
		"http://user:pass@localhost:8080",
	}
	for _, value := range invalid {
		builder := core.New[*WebHostBuilder]()
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("UseUrls(%q) did not panic", value)
				}
			}()
			builder.UseUrls(value)
		}()
	}
}

func TestCreateDefaultWebHostBuilderUsesDirectoryName(t *testing.T) {
	root := t.TempDir()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })
	builder := CreateDefaultWebHostBuilder().(*WebHostBuilder)
	if got := builder._environment.ApplicationName().Get(); got != filepath.Base(root) {
		t.Fatalf("application name = %q, want %q", got, filepath.Base(root))
	}
}

func TestResolveContentRootPath(t *testing.T) {
	builder := core.New[*WebHostBuilder]()
	base := t.TempDir()
	if got := builder.ResolveContentRootPath("child", base); got != filepath.Join(base, "child") {
		t.Fatalf("relative content root = %q", got)
	}
	absolute := filepath.Join(base, "absolute")
	if got := builder.ResolveContentRootPath(absolute, base); got != absolute {
		t.Fatalf("absolute content root = %q", got)
	}
	if got := builder.ResolveContentRootPath("", base); got != base {
		t.Fatalf("empty content root = %q", got)
	}
}

func TestStartupConfigureWithoutCallback(t *testing.T) {
	startup := core.New[*startup]()
	startup.Configure(nil, nil)
}
