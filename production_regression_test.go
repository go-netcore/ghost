package ghost

import (
	"bytes"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	abshosting "github.com/go-netcore/abs/hosting"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ginject"
)

type closeProbe struct {
	closed atomic.Int32
}

func (t *closeProbe) Close() error {
	t.closed.Add(1)
	return nil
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
		t.Fatalf("provider-owned Close calls = %d, want 1", got)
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
