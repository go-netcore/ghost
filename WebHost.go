// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/abs/server"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ghost/applicationKeys"
	"github.com/go-netcore/ghost/internal"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/hosting"
)

// WebHost implements hosting.IHost with the HTTP hosting features required by
// web applications.
type WebHost struct {
	_settings              internal.AppSettings
	_context               *webHostBuilderContext
	_services              ginject.IServiceCollection
	_startup               IStartup
	_applicationLifetime   *internal.ApplicationLifetime
	_hostingServices       core.IServiceProvider
	_applicationServices   core.IServiceProvider
	_server                server.IServer
	_config                configuration.IConfiguration
	_configurationBuilder  *configuration.Builder
	_options               internal.WebHostOptions
	_logger                logging.ILogger
	_hostedServiceExecutor *hosting.HostedServiceExecutor
	_app                   http.RequestHandler
	_mu                    sync.Mutex
	_started               bool
	_stopping              bool
	_shutdownOnce          sync.Once
	_finalizeOnce          sync.Once
	_shutdownDone          chan struct{}
	_serviceTokenSource    *threading.CancellationTokenSource
	_lifecycleMu           sync.Mutex
}

func (t *WebHost) Ctor() {
	t._shutdownDone = make(chan struct{})
}

func (t *WebHost) Ctor_(s ginject.IServiceCollection, p core.IServiceProvider, b *configuration.Builder, c configuration.IConfiguration, l logging.ILogger) {
	if t._shutdownDone == nil {
		t._shutdownDone = make(chan struct{})
	}
	if s == nil {
		panic("service collection cannot be nil")
	}
	if p == nil {
		panic("service provider cannot be nil")
	}
	if c == nil {
		panic("configuration cannot be nil")
	}
	t._config = c
	t._hostingServices = p
	t._services = s
	t._configurationBuilder = b
	t._logger = l
	if t._logger == nil {
		t._logger = core.New[*logging.Logger]()
	}
	t.initialize()
}

func (t *WebHost) initialize() {
	t._context = ginject.GetRequiredService[*webHostBuilderContext](t._hostingServices)
	t.ensureApplicationServices()
	t._applicationLifetime = ginject.GetRequiredService[*internal.ApplicationLifetime](t.Services())
	t._options = ginject.GetRequiredService[internal.WebHostOptions](t.Services())
	t._settings = ginject.GetRequiredService[internal.AppSettings](t.Services())
	t._logger.Information("initialize application dependency services - ok")
	if urls := t._config.Get(applicationKeys.ServerUrlsKey); urls == nil {
		addresses := make([]string, 0, len(t._settings.Server.Hosts))
		for _, host := range t._settings.Server.Hosts {
			addresses = append(addresses, fmt.Sprintf("%s://%s", host.Scheme, net.JoinHostPort(host.Address, strconv.Itoa(host.Port))))
		}
		t._config.Set(applicationKeys.ServerUrlsKey, strings.Join(addresses, ";"))
	}
}

func (t *WebHost) Server() core.Property[server.IServer] {
	return core.PropertyFactory(func() server.IServer {
		t._mu.Lock()
		defer t._mu.Unlock()
		return t._server
	}, func(server server.IServer) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._server = server
	})
}

func (t *WebHost) ServerFeatures() features.IFeatureCollection {
	t._mu.Lock()
	server := t._server
	t._mu.Unlock()
	if server == nil {
		return nil
	}
	return server.Features()
}

func (t *WebHost) Services() core.IServiceProvider {
	return t._applicationServices
}

func (t *WebHost) startAsync(cancellationToken *threading.CancellationToken) threading.Task {
	if cancellationToken == nil {
		cancellationToken = threading.NewCancellationTokenSource().Token()
	}
	if cancellationToken.IsCancel() {
		t._applicationLifetime.StopApplication()
		return t.shutdownAsync()
	}

	factory := ginject.GetRequiredService[http.IHttpContextFactory](t._applicationServices)
	hostingApp := core.New[*http.DefaultApplication](t._app, factory)
	executor := ginject.GetRequiredService[*hosting.HostedServiceExecutor](t._applicationServices)
	t._mu.Lock()
	stopping := t._stopping
	server := t._server
	t._mu.Unlock()
	if stopping {
		return t.shutdownAsync()
	}
	if server == nil {
		panic("HTTP server is not initialized")
	}

	serviceSource := threading.NewCancellationTokenSource()
	t._mu.Lock()
	t._serviceTokenSource = serviceSource
	t._hostedServiceExecutor = executor
	t._mu.Unlock()
	startToken := serviceSource.Token()
	t.forwardExternalCancellation(cancellationToken, serviceSource)
	internal.PrintLogo()
	if !t._options.SuppressStatusMessages {
		t._logger.Information("hosting environment: %s", t._options.Environment)
	}
	hostedTask := executor.StartAsync(startToken)
	serverTask := server.StartAsync(hostingApp, startToken)
	if hostedTask == nil || serverTask == nil {
		t._applicationLifetime.StopApplication()
		return t.shutdownAsync()
	}
	t.observeServerExit(serverTask)

	startupAndRun := threading.RunTask(func(states ...any) {
		if !t.waitForStartupTask(hostedTask) {
			t.shutdownAsync().Wait()
			return
		}
		if hostedTask.IsCanceled() {
			if err := threading.TaskErrorOf(hostedTask); err != nil {
				t._logger.Error("hosted service startup failed: %v", err)
			} else {
				t._logger.Error("hosted service startup was canceled")
			}
			t._applicationLifetime.StopApplication()
			t.shutdownAsync().Wait()
			return
		}
		if serverTask.IsCompleted() || serverTask.IsCanceled() || threading.TaskErrorOf(serverTask) != nil {
			t._applicationLifetime.StopApplication()
			t.shutdownAsync().Wait()
			return
		}
		if cancellationToken.IsCancel() || t._applicationLifetime.ApplicationStopping().IsCancel() {
			if cancellationToken.IsCancel() {
				t._applicationLifetime.StopApplication()
			}
			t.shutdownAsync().Wait()
			return
		}
		t._applicationLifetime.NotifyStarted()
		t.WaitForShutdownAsync(cancellationToken).Wait()
	}, nil)
	return waitAllHostTasks(serverTask, startupAndRun)
}

func waitAllHostTasks(tasks ...threading.Task) threading.Task {
	return threading.RunTaskWithError(func(...any) error {
		var result error
		for _, task := range tasks {
			if task == nil {
				continue
			}
			task.Wait()
			if result == nil {
				result = threading.TaskErrorOf(task)
			}
		}
		return result
	}, nil)
}

func (t *WebHost) waitForStartupTask(task threading.Task) bool {
	if task == nil {
		return true
	}
	done := make(chan struct{})
	threading.RunTask(func(...any) {
		defer close(done)
		task.Wait()
	}, nil)
	select {
	case <-done:
		return true
	case <-t._applicationLifetime.ApplicationStopping().Done():
		return false
	}
}

func (t *WebHost) forwardExternalCancellation(source *threading.CancellationToken, target *threading.CancellationTokenSource) {
	if source == nil || target == nil {
		return
	}
	stop := func() {
		if t._applicationLifetime != nil {
			t._applicationLifetime.StopApplication()
		}
		target.Cancel()
	}
	if source.IsCancel() {
		stop()
		return
	}
	threading.RunTask(func(...any) {
		select {
		case <-source.Done():
			stop()
		case <-target.Token().Done():
		}
	}, nil)
}

func (t *WebHost) observeServerExit(task threading.Task) {
	if task == nil {
		return
	}
	threading.RunTask(func(...any) {
		defer func() {
			if recovered := recover(); recovered != nil {
				t._logger.Error("HTTP server failure monitor panicked: %v", recovered)
				if t._applicationLifetime != nil {
					t._applicationLifetime.StopApplication()
				}
			}
		}()
		task.Wait()
		if t.isStopping() || (t._applicationLifetime != nil && t._applicationLifetime.ApplicationStopping().IsCancel()) {
			return
		}
		if err := threading.TaskErrorOf(task); err != nil {
			t._logger.Error("HTTP server failed: %v", err)
		} else if task.IsCanceled() {
			t._logger.Error("HTTP server was canceled unexpectedly")
		} else {
			t._logger.Error("HTTP server exited unexpectedly")
		}
		if t._applicationLifetime != nil {
			t._applicationLifetime.StopApplication()
		}
	}, nil)
}

func (t *WebHost) StopAsync(cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTask(func(states ...any) {
		if t._applicationLifetime != nil {
			t._applicationLifetime.StopApplication()
		}
		t.shutdownAsync().Wait()
	}, nil)
}

func (t *WebHost) Run() {
	t.RunAsync(nil).Wait()
}

func (t *WebHost) RunAsync(cancellationToken *threading.CancellationToken) threading.Task {
	select {
	case <-t._shutdownDone:
		return threading.CompletedTask()
	default:
	}
	t._lifecycleMu.Lock()
	defer t._lifecycleMu.Unlock()
	select {
	case <-t._shutdownDone:
		return threading.CompletedTask()
	default:
	}
	t._mu.Lock()
	if t._started {
		t._mu.Unlock()
		panic("web host has already been started")
	}
	if t._stopping {
		t._mu.Unlock()
		return t.shutdownAsync()
	}
	t._started = true
	t._mu.Unlock()
	t.ensureServer()
	t.buildApplication()
	return t.startAsync(cancellationToken)
}

func (t *WebHost) WaitForShutdownAsync(cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTask(func(states ...any) {
		lifetime := t._applicationLifetime
		if lifetime == nil {
			return
		}
		if cancellationToken == nil {
			cancellationToken = threading.NewCancellationTokenSource().Token()
		}
		stopping := lifetime.ApplicationStopping()
		monitorSource := threading.NewCancellationTokenSource()
		defer monitorSource.Cancel()
		defer monitorSource.Dispose()
		threading.RunTask(func(...any) { forwardCancellation(cancellationToken, monitorSource) }, nil)
		threading.RunTask(func(...any) { forwardCancellation(stopping, monitorSource) }, nil)
		threading.RunTask(func(...any) {
			IO.SignalMonitor(func(signal os.Signal, host *WebHost) {
				switch signal {
				case syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT:
					host._logger.Information("waiting for shutdown...")
					host.StopAsync(nil)
				}
			}, monitorSource.Token(), time.Second*5, t)
		}, nil)

		if cancellationToken.IsCancel() {
			lifetime.StopApplication()
		}
		select {
		case <-cancellationToken.Done():
			lifetime.StopApplication()
		case <-stopping.Done():
		}
		if !stopping.IsCancel() {
			<-stopping.Done()
		}
		t.shutdownAsync().Wait()
	}, nil)
}

func (t *WebHost) buildApplication() {
	if t._startup == nil {
		panic("application startup is not configured")
	}
	factory := ginject.GetRequiredService[IApplicationBuilderFactory](t._hostingServices)
	server := t.Server().Get()
	if server == nil {
		panic("HTTP server is not initialized")
	}
	appBuilder := factory.CreateBuilder(server.Features())
	appBuilder.ApplicationServices().Set(t._applicationServices)
	appBuilder.SetProperty("__web_root_path", t._options.WebRootPath)
	appBuilder.SetProperty("__content_root_path", t._options.ContentRootPath)
	debugEnvironment, _ := t._config.Get(__debug_profile).(string)
	if t._options.UseDebugProfile && strings.EqualFold(t._options.Environment, debugEnvironment) {
		internal.UseDebugProfile(appBuilder)
	}
	t._startup.Configure(appBuilder, t._context)
	t._app = appBuilder.Build()
	t._logger.Information("build application - ok")
}

func (t *WebHost) ensureApplicationServices() {
	if t._applicationServices != nil {
		return
	}
	t.ensureStartup()
	t._startup.ConfigureServices(t._services, t._context)
	factory := ginject.GetRequiredService[ginject.IServiceProviderFactory](t._hostingServices)
	t._applicationServices = factory.CreateServiceProvider(factory.CreateBuilder(t._services))
}

func (t *WebHost) ensureStartup() {
	if t._startup != nil {
		return
	}
	if startup, ok := ginject.GetService[IStartup](t._hostingServices); ok {
		t._startup = startup
		return
	}
	if startup, ok := ginject.GetService[*startup](t._hostingServices); ok {
		t._startup = startup
		return
	}
	panic("application startup is not configured")
}

func (t *WebHost) ensureServer() {
	if t.Server().Get() != nil {
		return
	}
	t.Server().Set(ginject.GetRequiredService[server.IServer](t._applicationServices))
	serverFeatures := t.ServerFeatures()
	if serverFeatures == nil {
		panic("HTTP server returned nil feature collection")
	}
	features.Set[features.IHttpStaticFileFeature](core.New[*internal.HttpStaticFileFeature](t._options.ContentRootPath, t._options.WebRootPath), serverFeatures)
	if cert, ok := serverFeatures.Get(core.TypeOf[server.IServerCertificateFeature]()).(server.IServerCertificateFeature); ok && cert != nil {
		cert.CertFile().Set(t._settings.Server.Certificate.Cert)
		cert.KeyFile().Set(t._settings.Server.Certificate.Key)
	}
	addressesFeature, ok := serverFeatures.Get(core.TypeOf[server.IServerAddressesFeature]()).(server.IServerAddressesFeature)
	if !ok || addressesFeature == nil {
		panic("HTTP server does not provide the server addresses feature")
	}
	addresses := addressesFeature.Addresses()
	urls, _ := t._config.Get(applicationKeys.ServerUrlsKey).(string)
	if urls != "" {
		addressesFeature.PreferHostingUrls().Set(false)
		addresses.Clear()
		for _, value := range strings.Split(urls, ";") {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			if err := validateServerURL(value); err != nil {
				panic(err.Error())
			}
			addresses.Add(server.AddressString(value))
		}
	} else if addresses.Count() == 0 {
		t._logger.Warning("not found server address setting")
		addresses.Add("http://localhost:8080")
	}
}

func (t *WebHost) shutdownAsync() threading.Task {
	return threading.RunTask(func(states ...any) {
		t._shutdownOnce.Do(func() {
			t._lifecycleMu.Lock()
			t._mu.Lock()
			t._stopping = true
			server := t._server
			executor := t._hostedServiceExecutor
			lifetime := t._applicationLifetime
			serviceSource := t._serviceTokenSource
			applicationServices := t._applicationServices
			hostingServices := t._hostingServices
			t._mu.Unlock()
			t._lifecycleMu.Unlock()

			pendingTasks := make([]threading.Task, 0, 2)
			finalizationScheduled := false
			defer func() {
				if recovered := recover(); recovered != nil {
					t._logger.Error("host shutdown failed: %v", recovered)
				}
				if !finalizationScheduled {
					if len(pendingTasks) == 0 {
						t.finalizeShutdown(applicationServices, hostingServices, lifetime)
					} else {
						t.finalizeAfterTasks(pendingTasks, func() {
							t.finalizeShutdown(applicationServices, hostingServices, lifetime)
						})
					}
				}
				close(t._shutdownDone)
			}()

			timeout := t._options.ShutdownTimeout
			if timeout <= 0 {
				timeout = time.Second * 5
			}
			if serviceSource != nil {
				serviceSource.Cancel()
				defer serviceSource.Dispose()
			}
			if server != nil {
				task, timedOut := t.stopComponent("HTTP server", timeout, func(cancellationToken *threading.CancellationToken) threading.Task {
					return server.StopAsync(cancellationToken)
				})
				if timedOut && task != nil {
					pendingTasks = append(pendingTasks, task)
				}
			}
			if executor != nil {
				task, timedOut := t.stopComponent("hosted services", timeout, func(cancellationToken *threading.CancellationToken) threading.Task {
					return executor.StopAsync(cancellationToken)
				})
				if timedOut && task != nil {
					pendingTasks = append(pendingTasks, task)
				}
			}
			if len(pendingTasks) > 0 {
				t.finalizeAfterTasks(pendingTasks, func() {
					t.finalizeShutdown(applicationServices, hostingServices, lifetime)
				})
				finalizationScheduled = true
			}
		})
		<-t._shutdownDone
	}, nil)
}

func (t *WebHost) finalizeShutdown(
	applicationServices core.IServiceProvider,
	hostingServices core.IServiceProvider,
	lifetime *internal.ApplicationLifetime,
) {
	t._finalizeOnce.Do(func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t._logger.Error("host shutdown failed: %v", recovered)
			}
		}()
		t.closeConfigurationBuilder()
		t.closeServiceProvider("application", applicationServices)
		t.closeServiceProvider("hosting", hostingServices)
		if lifetime != nil {
			lifetime.NotifyStopped()
		}
		t._logger.Information("hosting terminated")
	})
}

func (t *WebHost) closeConfigurationBuilder() {
	if t._configurationBuilder == nil {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			if t._logger != nil {
				t._logger.Error("configuration builder close failed: %v", recovered)
			}
		}
	}()
	if err := t._configurationBuilder.Close(); err != nil && t._logger != nil {
		t._logger.Error("configuration builder close failed: %v", err)
	}
}

func (t *WebHost) closeServiceProvider(name string, provider core.IServiceProvider) {
	if provider == nil {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			t._logger.Error("%s service provider disposal failed: %v", name, recovered)
		}
	}()
	if disposer, ok := provider.(core.IDisposable); ok {
		disposer.Dispose()
	}
}

func (t *WebHost) finalizeAfterTasks(tasks []threading.Task, finalize func()) {
	if finalize == nil {
		return
	}
	var remaining atomic.Int32
	remaining.Store(int32(len(tasks)))
	for _, task := range tasks {
		if task == nil {
			if remaining.Add(-1) == 0 {
				finalize()
			}
			continue
		}
		threading.WhenCompleted(task, func() {
			if remaining.Add(-1) == 0 {
				finalize()
			}
		})
	}
	if remaining.Load() == 0 {
		finalize()
	}
}

func (t *WebHost) stopComponent(
	name string,
	timeout time.Duration,
	stop func(*threading.CancellationToken) threading.Task,
) (threading.Task, bool) {
	stopSource := threading.NewCancellationTokenSource()
	defer func() {
		stopSource.Cancel()
		stopSource.Dispose()
	}()

	task := t.stopTask(name, func() threading.Task {
		return stop(stopSource.Token())
	})
	return task, t.waitForComponent(name, task, timeout, stopSource)
}

func (t *WebHost) stopTask(name string, stop func() threading.Task) (task threading.Task) {
	defer func() {
		if recovered := recover(); recovered != nil {
			t._logger.Error("%s stop failed: %v", name, recovered)
			task = nil
		}
	}()
	return stop()
}

func (t *WebHost) waitForComponent(
	name string,
	task threading.Task,
	timeout time.Duration,
	stopSource *threading.CancellationTokenSource,
) bool {
	if task == nil {
		t._logger.Error("%s stop returned a nil task", name)
		return false
	}
	done := make(chan struct{})
	threading.WhenCompleted(task, func() {
		close(done)
	})
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return false
	case <-timer.C:
		if stopSource != nil {
			stopSource.Cancel()
		}
		t._logger.Warning("%s stop exceeded %s", name, timeout)
		return true
	}
}

func (t *WebHost) isStopping() bool {
	t._mu.Lock()
	defer t._mu.Unlock()
	return t._stopping
}

func forwardCancellation(source *threading.CancellationToken, target *threading.CancellationTokenSource) {
	if source == nil || target == nil {
		return
	}
	select {
	case <-source.Done():
		target.Cancel()
	case <-target.Token().Done():
	}
}
