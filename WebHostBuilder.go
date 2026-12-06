// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import (
	"os"
	"regexp"
	"strings"
	"time"
)
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/server"
	"github.com/go-netcore/banality"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/ghost/applicationKeys"
	"github.com/go-netcore/ghost/internal"
	"github.com/go-netcore/ginject"
	"github.com/go-netcore/hosting"
)

var envEvent core.A1[IWebHostEnvironment]
var appEvent core.A2[IWebHostBuilderContext, configuration.IConfigurationBuilder]
var servicesEvent core.A2[IWebHostBuilderContext, ginject.IServiceCollection]

type WebHostBuilder struct {
	_environment                      *internal.WebHostEnvironment
	_configurationBuilder             *configuration.Builder
	_configuration					  configuration.IConfiguration
	_context                          *webHostBuilderContext
	_configureEnv                     core.EVENT_A1[IWebHostEnvironment]
	_configureServices                core.EVENT_A2[IWebHostBuilderContext, ginject.IServiceCollection]
	_configureAppConfigurationBuilder core.EVENT_A2[IWebHostBuilderContext, configuration.IConfigurationBuilder]
	_logger                           logging.ILogger
	_useStartupFile					  bool
	_useConfigureApp				  bool
	_webHostBuilt                     bool
}

func (t *WebHostBuilder) Ctor() {
	t._environment = core.New[*internal.WebHostEnvironment]()
	t._configurationBuilder = core.New[*configuration.Builder]()
	t._context = &webHostBuilderContext{ _environment: t._environment }
	t._configureEnv = envEvent
	t._configureServices = servicesEvent
	t._configureAppConfigurationBuilder = appEvent
	t._logger = core.New[*logging.Logger]()

}

func (t *WebHostBuilder) Ctor_(name, path string) {
	t.Ctor()
	t._configurationBuilder.Properties()[applicationKeys.ApplicationNameKey] = name
	t._configurationBuilder.Properties()[applicationKeys.StartupAssemblyKey] = path
	t._configurationBuilder.Properties()[applicationKeys.ContentRootKey] = path
	t._configurationBuilder.Properties()[applicationKeys.WebRootKey] = path + "/wwwroot"
}
// ConfigureEnvironment configure the environment variables of
// the host.
func (t *WebHostBuilder) ConfigureEnvironment(f func(IWebHostEnvironment)) IWebHostBuilder {
	if f == nil {
		panic("configure function cannot be nil")
	}
	t._configureEnv = t._configureEnv.Add(f)
	return t
}
// ConfigureAppConfiguration configure the configuration of the
// application.
func (t *WebHostBuilder) ConfigureAppConfiguration(f func(context IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder)) IWebHostBuilder {
	if f == nil {
		panic("configure function cannot be nil")
	}
	t._configureAppConfigurationBuilder = t._configureAppConfigurationBuilder.Add(f)
	return t
}

func (t *WebHostBuilder) ConfigureServices(f func(IWebHostBuilderContext, ginject.IServiceCollection)) IWebHostBuilder {
	if f == nil {
		panic("argument cannot be nil")
	}
	t._configureServices = t._configureServices.Add(f)
	return t
}

func (t *WebHostBuilder) ConfigureLogging(configure func(options *logging.Options)) IWebHostBuilder {
	if configure == nil {
		panic("configure function cannot be nil")
	}
	t.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
		services.ReplaceByFactory(core.TypeOf[logging.Options](), func(provider core.IServiceProvider) any {
			o := core.New[*logging.Options]()
			configure(o)
			return *o
		}, ginject.Singleton)
	})
	return t
}

func (t *WebHostBuilder) Configure(f func(http.IApplicationBuilder, IWebHostBuilderContext)) IWebHostBuilder {
	if f == nil {
		panic("configure function cannot be nil")
	}
	if t._useStartupFile {
		panic("'Configure' and 'UseStartup' cannot be used simultaneously")
	}
	t._useConfigureApp = true
	return t.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
		ginject.AddSingletonByFactory(func(s core.IServiceProvider) *startup {
			return core.New[*startup](f)
		}, services)
	})
}

func (t *WebHostBuilder) GetSetting(key string) string {
	return t._configurationBuilder.Properties()[key].(string)
}

func (t *WebHostBuilder) AddSetting(key string, value string) {
	t._configurationBuilder.Properties()[key] = value
}

func (t *WebHostBuilder) UseServer(configure func(context IWebHostBuilderContext, services core.IServiceProvider) server.IServer) IWebHostBuilder {
	if configure == nil {
		panic("configure function cannot be nil")
	}
	return t.ConfigureServices(func(c IWebHostBuilderContext, s ginject.IServiceCollection) {
		ginject.AddSingletonByFactory(func(p core.IServiceProvider) server.IServer {
			result := configure(c, p)
			if obj := result.Features().Get(core.TypeOf[server.IServerAddressesFeature]()); obj == nil {
				result.Features().Set(core.TypeOf[server.IServerAddressesFeature](), p.GetService(core.TypeOf[server.IServerAddressesFeature]()))
			}
			if obj := result.Features().Get(core.TypeOf[server.IServerCertificateFeature]()); obj == nil {
				result.Features().Set(core.TypeOf[server.IServerCertificateFeature](), p.GetService(core.TypeOf[server.IServerCertificateFeature]()))
			}
			return result
		}, s)
	})
}

func (t *WebHostBuilder) ConfigureBanality(configure func(ctx IWebHostBuilderContext, options *server.Options)) IWebHostBuilder {
	return t.ConfigureServices(func(context IWebHostBuilderContext, services ginject.IServiceCollection) {
		o := core.New[*server.Options]()
		configure(context, o)
		services.AddSingletonByFactory(core.TypeOf[server.Options](), func(provider core.IServiceProvider) any {
			return o
		})
	})
}

func (t *WebHostBuilder) UseServiceProviderFactory(builder ginject.IServiceProviderFactory) IWebHostBuilder {
	if builder == nil {
		panic("argument cannot be nil")
	}
	return t.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
		services.Replace(core.TypeOf[ginject.IServiceProviderFactory](), core.GetType(builder), ginject.Singleton)
	})
}

func (t *WebHostBuilder) UseStartup(startup IStartup) IWebHostBuilder {
	if startup == nil {
		panic("argument cannot be nil")
	}
	if t._useConfigureApp {
		panic("'Configure' and 'UseStartup' cannot be used simultaneously")
	}
	t._useStartupFile = true
	return t.ConfigureServices(func(_ IWebHostBuilderContext, services ginject.IServiceCollection) {
		services.Replace(core.TypeOf[IStartup](), core.GetType(startup), ginject.Singleton)
	})
}

func (t *WebHostBuilder) UseUrls(urls ...string) IWebHostBuilder {
	for _, v := range urls {
		if ok, err := regexp.MatchString("^((https|http)?:\\/\\/)[\\d]{1,3}\\.[\\d]{1,3}\\.[\\d]{1,3}\\.[\\d]{1,3}:[\\d]{2,4}", v); !ok {
			if err != nil {
				panic(err.Error())
			} else {
				panic("the url format invalid")
			}
		}
	}
	t.AddSetting(applicationKeys.ServerUrlsKey, strings.Join(urls, ";"))
	return t
}

const __debug_profile = "__debug_profile"
func (t *WebHostBuilder) UseDebug(environment string) IWebHostBuilder {
	t._context._debug = true
	t.AddSetting(__debug_profile, environment)
	return t
}

func (t *WebHostBuilder) Build() hosting.IHost {
	__logf("%c[1;40;32m%s%c[0m", 0x1b, "framework now starting...", 0x1b)
	if t._webHostBuilt {
		panic("cannot build multiple HTTP service instances")
	}
	t._webHostBuilt = true
	hostServices := t.buildServices()
	appServices := hostServices.Clone()
	provider := hostServices.BuildServiceProvider(nil)
	return core.New[*WebHost](appServices, provider, t._configuration, t._logger)
}

func (t *WebHostBuilder) ResolveContentRootPath(contentRootPath string, basePath string) string {
	if contentRootPath == "" {
		return basePath
	}
	root, _ := os.Getwd()
	if contentRootPath == root {
		return contentRootPath
	}
	return basePath + "/" + contentRootPath
}

func (t *WebHostBuilder) buildServices() ginject.IServiceCollection {
	services := core.New[*ginject.ServiceCollection]()
	ginject.AddSingletonByFactory(func(p core.IServiceProvider) internal.WebHostOptions {
		ctx := ginject.GetRequiredService[*webHostBuilderContext](p)
		wo := core.New[internal.WebHostOptions]()
		wo.ApplicationName = ctx.HostingEnvironment().ApplicationName().Get()
		wo.StartupPackage = ctx.HostingEnvironment().ContentRootPath().Get()
		wo.Environment = ctx.HostingEnvironment().EnvironmentName().Get()
		wo.ContentRootPath = ctx.HostingEnvironment().ContentRootPath().Get()
		wo.WebRootPath = ctx.HostingEnvironment().WebRootPath().Get()
		wo.SuppressStatusMessages = false
		wo.ShutdownTimeout = time.Second * 5
		wo.UseDebugProfile = t._context.Debug()
		return wo
	}, services)
	ginject.AddSingletonByFactory(func(core.IServiceProvider) internal.WebHostEnvironment {
		if t._environment.ApplicationName().Get() == "" {
			t._environment.ApplicationName().Set(t.GetSetting(applicationKeys.ApplicationNameKey))
		}
		if t._environment.ContentRootPath().Get() == "" {
			t._environment.ContentRootPath().Set(t.GetSetting(applicationKeys.ContentRootKey))
		}
		if t._environment.WebRootPath().Get() == "" {
			t._environment.WebRootPath().Set(t.GetSetting(applicationKeys.WebRootKey))
		}
		return *t._environment
	}, services)

	ginject.AddSingletonByFactory(func(p core.IServiceProvider) *webHostBuilderContext {
		env := ginject.GetRequiredService[internal.WebHostEnvironment](p)
		if env.EnvironmentName().Get() == "" {
			env.EnvironmentName().Set("development")
		}
		t._context._environment = &env
		return t._context
	}, services)

	filename := t._context.configurationFile()
	t._configurationBuilder.AddJsonFile(filename, false, false)
	t.AddSetting(applicationKeys.DefaultConfigurationFileKey, filename)
	t.AddSetting(applicationKeys.EnvironmentKey, t._environment.EnvironmentName().Get())
	t._context._configuration = t._configurationBuilder.Build()
	t._configureAppConfigurationBuilder.Invoke(t._context, t._configurationBuilder)
	t._configuration = t._configurationBuilder.Build()
	ginject.AddSingletonByFactory(func(core.IServiceProvider) configuration.IConfiguration {
		return t._configuration
	}, services)
	__logf(__log_format, 0x1b, "initialize configuration", "ok", 0x1b)
	ginject.AddSingletonByFactory(func(provider core.IServiceProvider) internal.AppSettings {
		settings := internal.AppSettings{}
		t._configuration.Provider(filename).Bind(&settings)
		return settings
	}, services)

	ginject.AddTransient[IApplicationBuilderFactory, *internal.ApplicationBuilderFactory](services)
	ginject.AddSingleton[http.IMiddlewareFactory, *http.MiddlewareFactory](services)
	ginject.AddSingleton[ginject.IServiceProviderFactory, *ginject.DefaultServiceProviderFactory](services)

	ginject.AddSingletonByFactory(func(provider core.IServiceProvider) logging.Options {
		var log internal.LoggingOptions
		t._configuration.Provider(filename).GetSection("logging").Bind(&log)
		options := core.New[*logging.Options]()
		options.SetLevel(log.LogLevel)
		return *options
	}, services)

	services.AddTransient(core.TypeOf[logging.ILogger](), core.TypeOf[*logging.Logger]())
	t._configureServices.Invoke(t._context, services)
	ginject.AddSingletonByFactory(func(core.IServiceProvider) *internal.ApplicationLifetime {
		return core.New[*internal.ApplicationLifetime]()
	}, services)
	ginject.AddSingletonByFactory(func(p core.IServiceProvider) *hosting.HostedServiceExecutor {
		return core.New[*hosting.HostedServiceExecutor](ginject.GetServices[hosting.IHostedService](p))
	}, services)

	// try to add the default context factory to the contract collection
	// to avoid errors caused by unregistered IHttpContextFactory
	services.TryAdd(core.TypeOf[http.IHttpContextFactory](), core.TypeOf[*internal.DefaultHttpContextFactory](), ginject.Singleton)
	// add default server
	banality.AddDefaultServer(services)
	return services
}
