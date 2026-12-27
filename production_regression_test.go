package ghost

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	absconfiguration "github.com/go-netcore/abs/configuration"
	abshosting "github.com/go-netcore/abs/hosting"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ginject"
)

type closeProbe struct {
	closed atomic.Int32
}

func (t *closeProbe) Dispose() {
	t.closed.Add(1)
}

type startupGateService struct {
	started chan struct{}
	release chan struct{}
}

func newStartupGateService() *startupGateService {
	return &startupGateService{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (t *startupGateService) StartAsync(*threading.CancellationToken) threading.Task {
	close(t.started)
	return threading.RunTask(func(...any) {
		<-t.release
	}, nil)
}

func (t *startupGateService) StopAsync(*threading.CancellationToken) threading.Task {
	return threading.CompletedTask()
}

type stopTokenObservation struct {
	token           *threading.CancellationToken
	canceledAtEntry bool
}

type stopTokenProbeService struct {
	startTokens chan *threading.CancellationToken
	stopTokens  chan stopTokenObservation
	waitForStop bool
}

func (t *stopTokenProbeService) StartAsync(cancellationToken *threading.CancellationToken) threading.Task {
	if t.startTokens != nil {
		t.startTokens <- cancellationToken
	}
	return threading.CompletedTask()
}

func (t *stopTokenProbeService) StopAsync(cancellationToken *threading.CancellationToken) threading.Task {
	if t.stopTokens != nil {
		t.stopTokens <- stopTokenObservation{
			token:           cancellationToken,
			canceledAtEntry: cancellationToken == nil || cancellationToken.IsCancel(),
		}
	}
	if !t.waitForStop {
		return threading.CompletedTask()
	}
	return threading.RunTask(func(...any) {
		if cancellationToken != nil {
			<-cancellationToken.Done()
		}
	}, nil)
}

type blockingStopService struct {
	entered chan struct{}
	release chan struct{}
}

func (t *blockingStopService) StartAsync(*threading.CancellationToken) threading.Task {
	return threading.CompletedTask()
}

func (t *blockingStopService) StopAsync(*threading.CancellationToken) threading.Task {
	if t.entered != nil {
		select {
		case t.entered <- struct{}{}:
		default:
		}
	}
	return threading.RunTask(func(...any) {
		<-t.release
	}, nil)
}

func waitUntil(t *testing.T, condition func() bool, description string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", description)
		}
		time.Sleep(time.Millisecond)
	}
}

func waitTask(t *testing.T, task threading.Task) bool {
	t.Helper()
	done := make(chan struct{})
	go func() {
		task.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(2 * time.Second):
		return false
	}
}

var watchedFileWriteSequence atomic.Int64

const (
	fileWatcherStackMarker  = "core/IO.(*FileWatcher).run"
	reloadWorkerStackMarker = "configuration.(*reloadQueue).run"
)

func replaceWatchedFile(t *testing.T, path string, content string) {
	t.Helper()
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", temporary, err)
	}
	modification := time.Now().Add(time.Duration(watchedFileWriteSequence.Add(1)) * time.Second)
	if err := os.Chtimes(temporary, modification, modification); err != nil {
		t.Fatalf("set modification time for %s: %v", temporary, err)
	}
	if err := os.Rename(temporary, path); err != nil {
		t.Fatalf("replace %s: %v", path, err)
	}
}

func countGoroutinesWithStack(marker string) int {
	buffer := make([]byte, 1<<20)
	for {
		length := runtime.Stack(buffer, true)
		if length < len(buffer) {
			return strings.Count(string(buffer[:length]), marker)
		}
		buffer = make([]byte, len(buffer)*2)
	}
}

func capturePanic(action func()) (recovered any) {
	defer func() {
		recovered = recover()
	}()
	action()
	return nil
}

func TestWebHostRunHonorsExternalCancellation(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	source := threading.NewCancellationTokenSource()
	defer source.Dispose()

	runTask := host.RunAsync(source.Token())
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")

	source.Cancel()
	if !waitTask(t, runTask) {
		_ = host.StopAsync(nil)
		t.Fatal("RunAsync did not stop after external cancellation")
	}
	if server.stops.Load() == 0 {
		t.Fatal("external cancellation did not stop the server")
	}
	if !host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("external cancellation did not notify application stopped")
	}
}

func TestWebHostStopWithCanceledTokenStillShutsDown(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")

	source := threading.NewCancellationTokenSource()
	source.Cancel()
	defer source.Dispose()
	_ = host.StopAsync(source.Token())
	if !waitTask(t, runTask) {
		_ = host.StopAsync(nil)
		t.Fatal("a canceled StopAsync token prevented host shutdown")
	}
	if server.stops.Load() == 0 {
		t.Fatal("server was not stopped")
	}
}

func TestWebHostStopPassesUncanceledStopTokens(t *testing.T) {
	serverStops := make(chan stopTokenObservation, 1)
	serviceStarts := make(chan *threading.CancellationToken, 1)
	serviceStops := make(chan stopTokenObservation, 1)
	service := &stopTokenProbeService{
		startTokens: serviceStarts,
		stopTokens:  serviceStops,
	}
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, server *testServer) {
		server.onStop = func(cancellationToken *threading.CancellationToken) {
			serverStops <- stopTokenObservation{
				token:           cancellationToken,
				canceledAtEntry: cancellationToken == nil || cancellationToken.IsCancel(),
			}
		}
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) abshosting.IHostedService {
				return service
			}, services)
		})
	})
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	host.StopAsync(nil).Wait()
	runTask.Wait()

	serverStop := <-serverStops
	serviceStop := <-serviceStops
	startToken := <-serviceStarts
	if serverStop.token == nil || serviceStop.token == nil || startToken == nil {
		t.Fatal("expected non-nil startup and stop tokens")
	}
	if serverStop.canceledAtEntry || serviceStop.canceledAtEntry {
		t.Fatal("StopAsync received an already canceled stop token")
	}
	if serverStop.token == serviceStop.token {
		t.Fatal("HTTP server and hosted services shared the same stop token")
	}
	if serverStop.token == startToken || serviceStop.token == startToken {
		t.Fatal("StopAsync reused the startup cancellation token")
	}
	if !startToken.IsCancel() {
		t.Fatal("startup cancellation token was not canceled during shutdown")
	}
	if !serverStop.token.IsCancel() || !serviceStop.token.IsCancel() {
		t.Fatal("stop tokens were not canceled after shutdown completed")
	}
}

func TestWebHostStopCancelsStopTokensOnTimeout(t *testing.T) {
	serverStops := make(chan stopTokenObservation, 1)
	serviceStops := make(chan stopTokenObservation, 1)
	service := &stopTokenProbeService{
		stopTokens:  serviceStops,
		waitForStop: true,
	}
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, server *testServer) {
		server.onStop = func(cancellationToken *threading.CancellationToken) {
			serverStops <- stopTokenObservation{
				token:           cancellationToken,
				canceledAtEntry: cancellationToken == nil || cancellationToken.IsCancel(),
			}
		}
		server.stopTask = func(cancellationToken *threading.CancellationToken) threading.Task {
			return threading.RunTask(func(...any) {
				if cancellationToken != nil {
					<-cancellationToken.Done()
				}
			}, nil)
		}
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) abshosting.IHostedService {
				return service
			}, services)
		})
	})
	host._options.ShutdownTimeout = 50 * time.Millisecond
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	if !waitTask(t, host.StopAsync(nil)) {
		t.Fatal("WebHost stop did not finish after component timeouts")
	}
	runTask.Wait()

	serverStop := <-serverStops
	serviceStop := <-serviceStops
	if serverStop.token == nil || serviceStop.token == nil {
		t.Fatal("StopAsync received a nil cancellation token")
	}
	if serverStop.canceledAtEntry || serviceStop.canceledAtEntry {
		t.Fatal("StopAsync received an already canceled stop token")
	}
	if !serverStop.token.IsCancel() || !serviceStop.token.IsCancel() {
		t.Fatal("stop tokens were not canceled after ShutdownTimeout expired")
	}
}

func TestWebHostShutdownTimeoutDefersProviderDisposal(t *testing.T) {
	serverRelease := make(chan struct{})
	serverStopEntered := make(chan struct{}, 1)
	service := &blockingStopService{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	probe := &closeProbe{}
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, server *testServer) {
		server.onStop = func(*threading.CancellationToken) {
			select {
			case serverStopEntered <- struct{}{}:
			default:
			}
		}
		server.stopTask = func(*threading.CancellationToken) threading.Task {
			return threading.RunTask(func(...any) {
				<-serverRelease
			}, nil)
		}
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) *closeProbe {
				return probe
			}, services)
			ginject.AddSingletonByFactory(func(core.IServiceProvider) abshosting.IHostedService {
				return service
			}, services)
		})
	})
	if ginject.GetRequiredService[*closeProbe](host.Services()) == nil {
		t.Fatal("disposable resource was not resolved")
	}
	host._options.ShutdownTimeout = 50 * time.Millisecond
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")

	if !waitTask(t, host.StopAsync(nil)) {
		t.Fatal("WebHost stop did not return after ShutdownTimeout")
	}
	<-serverStopEntered
	<-service.entered
	if got := probe.closed.Load(); got != 0 {
		t.Fatalf("provider disposed while components were still stopping: %d", got)
	}
	if host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("application stopped before outstanding stop tasks completed")
	}

	close(serverRelease)
	close(service.release)
	waitUntil(t, func() bool {
		return probe.closed.Load() == 1
	}, "provider disposal after stop tasks completed")
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStopped().IsCancel()
	}, "application stopped notification")
	if !waitTask(t, runTask) {
		t.Fatal("RunAsync did not complete after shutdown")
	}
}

func TestWebHostShutdownTimeoutWaitsForAllTimedOutComponents(t *testing.T) {
	serverRelease := make(chan struct{})
	serverDone := make(chan struct{}, 1)
	service := &blockingStopService{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	probe := &closeProbe{}
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, server *testServer) {
		server.stopTask = func(*threading.CancellationToken) threading.Task {
			return threading.RunTask(func(...any) {
				<-serverRelease
				serverDone <- struct{}{}
			}, nil)
		}
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) *closeProbe {
				return probe
			}, services)
			ginject.AddSingletonByFactory(func(core.IServiceProvider) abshosting.IHostedService {
				return service
			}, services)
		})
	})
	if ginject.GetRequiredService[*closeProbe](host.Services()) == nil {
		t.Fatal("disposable resource was not resolved")
	}
	host._options.ShutdownTimeout = 50 * time.Millisecond
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	if !waitTask(t, host.StopAsync(nil)) {
		t.Fatal("WebHost stop did not return after ShutdownTimeout")
	}
	<-service.entered

	close(serverRelease)
	<-serverDone
	time.Sleep(20 * time.Millisecond)
	if got := probe.closed.Load(); got != 0 {
		t.Fatalf("provider disposed before all timed out components stopped: %d", got)
	}
	if host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("application stopped before all timed out components stopped")
	}

	close(service.release)
	waitUntil(t, func() bool {
		return probe.closed.Load() == 1
	}, "provider disposal after all stop tasks completed")
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStopped().IsCancel()
	}, "application stopped notification")
	if !waitTask(t, runTask) {
		t.Fatal("RunAsync did not complete after shutdown")
	}
}

func TestWebHostClosesApplicationProviderOnShutdown(t *testing.T) {
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) *closeProbe {
				return &closeProbe{}
			}, services)
		})
	})
	probe := ginject.GetRequiredService[*closeProbe](host.Services())
	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	host.StopAsync(nil).Wait()
	runTask.Wait()
	if got := probe.closed.Load(); got != 1 {
		t.Fatalf("provider-owned Dispose calls = %d, want 1", got)
	}
}

func TestWebHostNotifiesStartedAfterHostedServicesStart(t *testing.T) {
	service := newStartupGateService()
	host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
		builder.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
			ginject.AddSingletonByFactory(func(core.IServiceProvider) abshosting.IHostedService {
				return service
			}, services)
		})
	})
	runTask := host.RunAsync(nil)
	select {
	case <-service.started:
	case <-time.After(2 * time.Second):
		_ = host.StopAsync(nil)
		t.Fatal("hosted service did not start")
	}
	if host._applicationLifetime.ApplicationStarted().IsCancel() {
		close(service.release)
		_ = host.StopAsync(nil)
		runTask.Wait()
		t.Fatal("application started was notified before hosted service completed startup")
	}
	close(service.release)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start after hosted service")
	_ = host.StopAsync(nil)
	runTask.Wait()
}

func TestWebHostDoesNotNotifyStartedWhenServerExitsBeforeStartup(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	server.startTask = threading.CompletedTask()
	var startedBeforeStopping atomic.Bool
	host._applicationLifetime.ApplicationStarted().Register(func([]any) {
		if !host._applicationLifetime.ApplicationStopping().IsCancel() {
			startedBeforeStopping.Store(true)
		}
	})

	runTask := host.RunAsync(nil)
	if !waitTask(t, runTask) {
		_ = host.StopAsync(nil)
		t.Fatal("RunAsync did not stop after server exited during startup")
	}
	if startedBeforeStopping.Load() {
		t.Fatal("application started was notified after the server exited")
	}
	if host._applicationLifetime.ApplicationStarted().IsCancel() {
		t.Fatal("application started token was canceled when the server exited before startup")
	}
	if !host._applicationLifetime.ApplicationStopped().IsCancel() {
		t.Fatal("application stopped was not notified after server exit")
	}
}

func TestWebHostLogsEnvironmentBeforeStartingServer(t *testing.T) {
	host, server := newBuiltTestHost(t, nil)
	var output bytes.Buffer
	options := core.New[*logging.Options]()
	options.SetColor(false)
	options.SetWriter(&output)
	logger := &logging.Logger{}
	logger.CtorOptions(*options)
	host._logger = logger

	var environmentLogged atomic.Bool
	server.onStart = func() {
		environmentLogged.Store(strings.Contains(output.String(), "hosting environment: development"))
	}

	runTask := host.RunAsync(nil)
	waitUntil(t, func() bool {
		return host._applicationLifetime.ApplicationStarted().IsCancel()
	}, "application start")
	if !environmentLogged.Load() {
		_ = host.StopAsync(nil)
		runTask.Wait()
		t.Fatal("hosting environment was not logged before the server started")
	}
	_ = host.StopAsync(nil)
	runTask.Wait()
}

func TestWebHostShutdownClosesConfigurationRuntime(t *testing.T) {
	watcherBaseline := countGoroutinesWithStack(fileWatcherStackMarker)
	reloadBaseline := countGoroutinesWithStack(reloadWorkerStackMarker)

	const hostCount = 4
	type reloadProbe struct {
		path  string
		count atomic.Int32
	}
	hosts := make([]*WebHost, 0, hostCount)
	probes := make([]*reloadProbe, 0, hostCount)
	for index := 0; index < hostCount; index++ {
		probe := &reloadProbe{}
		host, _ := newBuiltTestHost(t, func(builder *WebHostBuilder, _ *testServer) {
			root := builder._environment.ContentRootPath().Get()
			probe.path = filepath.Join(root, "reload.json")
			if err := os.WriteFile(probe.path, []byte(`{"value":"initial"}`), 0o600); err != nil {
				t.Fatalf("write %s: %v", probe.path, err)
			}
			builder._configurationBuilder.ReloadDelay().Set(10 * time.Millisecond)
			builder._configurationBuilder.SetFileLoadExceptionHandler(func(absconfiguration.IFileLoadExceptionContext) {
				probe.count.Add(1)
			})
			builder.ConfigureAppConfiguration(func(_ IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder) {
				configurationBuilder.AddJsonFile("reload.json", false, true)
			})
		})
		hosts = append(hosts, host)
		probes = append(probes, probe)
	}
	waitUntil(t, func() bool {
		return countGoroutinesWithStack(fileWatcherStackMarker) >= watcherBaseline+hostCount &&
			countGoroutinesWithStack(reloadWorkerStackMarker) >= reloadBaseline+hostCount
	}, "configuration runtimes to start")

	for _, probe := range probes {
		replaceWatchedFile(t, probe.path, `{"value":}`)
	}
	for index, probe := range probes {
		waitUntil(t, func() bool {
			return probe.count.Load() > 0
		}, "configuration reload callback before shutdown")
		if probe.count.Load() == 0 {
			t.Fatalf("host %d did not observe a configuration reload", index)
		}
	}

	runTasks := make([]threading.Task, 0, hostCount)
	for _, host := range hosts {
		runTasks = append(runTasks, host.RunAsync(nil))
	}
	for _, host := range hosts {
		waitUntil(t, func() bool {
			return host._applicationLifetime.ApplicationStarted().IsCancel()
		}, "application start")
	}
	for _, host := range hosts {
		if !waitTask(t, host.StopAsync(nil)) {
			t.Fatal("WebHost stop did not finish")
		}
	}
	for _, task := range runTasks {
		if !waitTask(t, task) {
			t.Fatal("RunAsync did not finish after shutdown")
		}
	}
	waitUntil(t, func() bool {
		return countGoroutinesWithStack(fileWatcherStackMarker) == watcherBaseline &&
			countGoroutinesWithStack(reloadWorkerStackMarker) == reloadBaseline
	}, "configuration runtimes to stop")

	reloadCounts := make([]int32, len(probes))
	for index, probe := range probes {
		reloadCounts[index] = probe.count.Load()
	}
	for _, probe := range probes {
		replaceWatchedFile(t, probe.path, `{"value":}`)
	}
	time.Sleep(100 * time.Millisecond)
	for index, probe := range probes {
		if got := probe.count.Load(); got != reloadCounts[index] {
			t.Fatalf("host %d received a reload after shutdown: before=%d after=%d", index, reloadCounts[index], got)
		}
	}
}

func TestWebHostBuilderClosesConfigurationRuntimeOnBuildFailure(t *testing.T) {
	watcherBaseline := countGoroutinesWithStack(fileWatcherStackMarker)
	reloadBaseline := countGoroutinesWithStack(reloadWorkerStackMarker)

	const attempts = 4
	for attempt := 0; attempt < attempts; attempt++ {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, "app.dev.json"), []byte(`{}`), 0o600); err != nil {
			t.Fatal(err)
		}
		reloadPath := filepath.Join(root, "reload.json")
		if err := os.WriteFile(reloadPath, []byte(`{"value":"initial"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		var reloads atomic.Int32
		builder := core.New[*WebHostBuilder]("ghost-test", root)
		builder._configurationBuilder.ReloadDelay().Set(10 * time.Millisecond)
		builder._configurationBuilder.SetFileLoadExceptionHandler(func(absconfiguration.IFileLoadExceptionContext) {
			reloads.Add(1)
		})
		builder.ConfigureAppConfiguration(func(_ IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder) {
			configurationBuilder.AddJsonFile("reload.json", false, true)
		})
		builder.ConfigureServices(func(IWebHostBuilderContext, ginject.IServiceCollection) {
			panic("configuration build failure")
		})

		recovered := capturePanic(func() {
			builder.Build()
		})
		if recovered == nil {
			t.Fatalf("attempt %d: Build() did not panic", attempt)
		}
		waitUntil(t, func() bool {
			return countGoroutinesWithStack(fileWatcherStackMarker) == watcherBaseline &&
				countGoroutinesWithStack(reloadWorkerStackMarker) == reloadBaseline
		}, "configuration runtime cleanup after build failure")

		replaceWatchedFile(t, reloadPath, `{"value":}`)
		time.Sleep(50 * time.Millisecond)
		if got := reloads.Load(); got != 0 {
			t.Fatalf("attempt %d: failed Build left configuration reload active: %d callbacks", attempt, got)
		}
	}
}
