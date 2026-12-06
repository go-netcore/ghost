// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import (
	"fmt"
	"os"
	"strings"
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

func __use_debug_profile(app http.IApplicationBuilder)

// WebHost implemented the hosting.IHost interface with web features to hosting
// web applications.
type WebHost struct {
	_settings					internal.AppSettings
	_context					*webHostBuilderContext
	_services					ginject.IServiceCollection
	_startup					IStartup
	_applicationLifetime		*internal.ApplicationLifetime
	_hostingServices			core.IServiceProvider
	_applicationServices		core.IServiceProvider
	_server						server.IServer
	_config						configuration.IConfiguration
	_options               		internal.WebHostOptions
	_logger                		logging.ILogger
	_hostedServiceExecutor 		*hosting.HostedServiceExecutor
	_app                   		http.RequestHandler
}

func (t *WebHost) Ctor() {}

func (t *WebHost) Ctor_(s ginject.IServiceCollection, p core.IServiceProvider, c configuration.IConfiguration, l logging.ILogger) {
	if s == nil {
		panic("")
	}
	if p == nil {
		panic("")
	}
	if c == nil {
		panic("")
	}
	t._config = c
	t._hostingServices = p
	t._services = s
	t._logger = l
	t.initialize()
}

func (t *WebHost) initialize() {
	t._context = ginject.GetRequiredService[*webHostBuilderContext](t._hostingServices)
	t.ensureApplicationServices()
	t._options = ginject.GetRequiredService[internal.WebHostOptions](t.Services())
	t._settings = ginject.GetRequiredService[internal.AppSettings](t.Services())
	__logf(__log_format, 0x1b, "initialize application dependency services", "ok", 0x1b)
	if urls := t._config.Get(applicationKeys.ServerUrlsKey); urls == nil {
		arr := make([]string, 0)
		for _, v := range t._settings.Server.Hosts {
			arr = append(arr, fmt.Sprintf("%s://%s:%d", v.Scheme, v.Address, v.Port))
		}
		t._config.Set(applicationKeys.ServerUrlsKey, strings.Join(arr, ";"))
	}
}

func (t *WebHost) Server() core.Property[server.IServer] {
	return core.PropertyFactory(func() server.IServer {
		return t._server
	}, func(s server.IServer) { t._server = s })
}

func (t *WebHost) ServerFeatures() features.IFeatureCollection {
	if t._server != nil {
		return t._server.Features()
	}
	return nil
}

func (t *WebHost) Services() core.IServiceProvider {
	return t._applicationServices
}

func (t *WebHost) startAsync(cancellationToken *threading.CancellationToken) threading.Task {
	t._hostedServiceExecutor = ginject.GetRequiredService[*hosting.HostedServiceExecutor](t._applicationServices)
	factory := ginject.GetRequiredService[http.IHttpContextFactory](t._applicationServices)
	hostingApp := core.New[*http.DefaultApplication](t._app, factory)
	th := t._hostedServiceExecutor.StartAsync(threading.CreateLinkedTokenSource(cancellationToken).Token())
	ts := t._server.StartAsync(hostingApp, nil)
	return threading.WhenAllTask(ts, th, t.WaitForShutdownAsync(threading.CreateLinkedTokenSource(cancellationToken).Token()))
}

func (t *WebHost) StopAsync(cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTask(func(states ...any) {
		t._applicationLifetime.StopApplication()
	}, cancellationToken)
}

func (t *WebHost) Run() {
	t.RunAsync(core.New[*threading.CancellationTokenSource]().Token()).Wait()
}

func (t *WebHost) RunAsync(cancellationToken *threading.CancellationToken) threading.Task {
	t.ensureServer()
	t.buildApplication()
	time.Sleep(time.Millisecond * 10)
	t._applicationLifetime = ginject.GetRequiredService[*internal.ApplicationLifetime](t._applicationServices)
	t._applicationLifetime.NotifyStarted()
	if !t._options.SuppressStatusMessages {
		__logf("%c[1;40;32mhosting environment:%c[0m %s", 0x1b, 0x1b, t._options.Environment)
	}
	return t.startAsync(threading.CreateLinkedTokenSource(cancellationToken, t._applicationLifetime.ApplicationStarted()).Token())
}

func (t *WebHost) WaitForShutdownAsync(cancellationToken *threading.CancellationToken) threading.Task {
	return threading.RunTask(func(states ...any) {
		t._applicationLifetime.ApplicationStopping().Register(func(states []any) {
			states[0].(*internal.ApplicationLifetime).NotifyStopped()
		}, t._applicationLifetime)
		t._applicationLifetime.ApplicationStopping().Register(func(states []any) {
			t._server.StopAsync(nil).Wait()
		})
		t._applicationLifetime.ApplicationStopped().Register(func(states []any) {
			__logf("%c[1;40;31mhosting terminated%c[0m", 0x1b, 0x1b)
		})

		IO.SignalMonitor(func(signal os.Signal, host *WebHost) {
			switch signal {
			case syscall.SIGHUP, syscall.SIGINT, syscall.SIGKILL, syscall.SIGTERM, syscall.SIGQUIT:
				fmt.Println()
				__logf("waiting for shutdown...")
				host.StopAsync(nil)
			}
		}, cancellationToken, time.Second * 5, t)
	}, cancellationToken)
}

func (t *WebHost) TT() hosting.IHost {
	return t
}

func (t *WebHost) buildApplication() {
	factory := ginject.GetRequiredService[IApplicationBuilderFactory](t._hostingServices)
	appBuilder := factory.CreateBuilder(t._server.Features())
	appBuilder.ApplicationServices().Set(t._applicationServices)
	appBuilder.Properties()["__web_root_path"] = t._options.WebRootPath
	appBuilder.Properties()["__content_root_path"] = t._options.ContentRootPath
	if t._options.UseDebugProfile && t._options.Environment == t._config.Get(__debug_profile) {
		__use_debug_profile(appBuilder)
	}
	t._startup.Configure(appBuilder, *&t._context)
	t._app = appBuilder.Build()
	__logf("%c[1;40;32m%s - %s%c[0m", 0x1b, "build application", "ok", 0x1b)
}

func (t *WebHost) ensureApplicationServices() {
	if t._applicationServices == nil {
		t.ensureStartup()
		t._startup.ConfigureServices(t._services, t._context)
		factory := ginject.GetRequiredService[ginject.IServiceProviderFactory](t._hostingServices)
		t._applicationServices = factory.CreateServiceProvider(factory.CreateBuilder(t._services))
	}
}

/*
ensureStartup
方法用于startup服务实例的确认，按情况选择使用内置/用户自定义的startup服务
*/
func (t *WebHost) ensureStartup() {
	if t._startup != nil {
		return
	}
	if s, ok := ginject.GetService[IStartup](t._hostingServices); ok {
		t._startup = s
	} else if s, ok := ginject.GetService[*startup](t._hostingServices); ok {
		t._startup = s
	} else {
		panic("not found appliaction configured, check web host config")
	}
}

/*
ensureServer

方法用于http服务器实例的确认，保证http监听服务被注册到容器中
*/
func (t *WebHost) ensureServer() {
	if t._server == nil {
		t._server = ginject.GetRequiredService[server.IServer](t._applicationServices)
		features.Set[features.IHttpStaticFileFeature](core.New[*internal.HttpStaticFileFeature](t._options.ContentRootPath, t._options.WebRootPath), t.ServerFeatures())
		cert := t.ServerFeatures().Get(core.TypeOf[server.IServerCertificateFeature]()).(server.IServerCertificateFeature)
		cert.CertFile().Set(t._settings.Server.Certificate.Cert)
		cert.KeyFile().Set(t._settings.Server.Certificate.Key)
		addr := t.ServerFeatures().Get(core.TypeOf[server.IServerAddressesFeature]()).(server.IServerAddressesFeature)
		addresses := addr.Addresses()
		var urls string
		if wsuk := t._config.Get(applicationKeys.ServerUrlsKey); wsuk != nil {
			if str, o := wsuk.(string); o {
				urls = str
			}
		}
		if urls != "" {
			addr.PreferHostingUrls().Set(false)
			arr := strings.Split(urls, ";")
			for _, v := range arr {
				if v != "" {
					addresses.Add(server.AddressString(v))
				}
			}
		} else {
			__logf("%c[1;40;33m%s%c[0m", 0x1b, "not found server address setting", 0x1b)
			addresses.Add("http://localhost:8080")
		}
	}
}
