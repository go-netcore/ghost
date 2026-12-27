// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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
	glogging "github.com/go-netcore/logging"
)

var envEvent core.A1[IWebHostEnvironment]
var appEvent core.A2[IWebHostBuilderContext, configuration.IConfigurationBuilder]
var servicesEvent core.A2[IWebHostBuilderContext, ginject.IServiceCollection]

type WebHostBuilder struct {
	_environment                      *internal.WebHostEnvironment
	_configurationBuilder             *configuration.Builder
	_configuration                    configuration.IConfiguration
	_context                          *webHostBuilderContext
	_configureEnv                     core.EVENT_A1[IWebHostEnvironment]
	_configureServices                core.EVENT_A2[IWebHostBuilderContext, ginject.IServiceCollection]
	_configureAppConfigurationBuilder core.EVENT_A2[IWebHostBuilderContext, configuration.IConfigurationBuilder]
	_logger                           logging.ILogger
	_useStartupFile                   bool
	_useConfigureApp                  bool
	_webHostBuilt                     bool
}

func (t *WebHostBuilder) Ctor() {
	t._environment = core.New[*internal.WebHostEnvironment]()
	t._configurationBuilder = core.New[*configuration.Builder]()
	t._context = &webHostBuilderContext{_environment: t._environment}
	t._configureEnv = envEvent
	t._configureServices = servicesEvent
	t._configureAppConfigurationBuilder = appEvent
	t._logger = core.New[*logging.Logger]()

}

func (t *WebHostBuilder) CtorPath(name, path string) {
	t.Ctor()
	if strings.TrimSpace(path) == "" {
		path, _ = os.Getwd()
	}
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	path = filepath.Clean(path)
	name = strings.TrimSpace(name)
	if name == "" {
		name = filepath.Base(path)
	}
	t._configurationBuilder.SetProperty(applicationKeys.ApplicationNameKey, name)
	t._configurationBuilder.SetProperty(applicationKeys.StartupAssemblyKey, path)
	t._configurationBuilder.SetProperty(applicationKeys.ContentRootKey, path)
	t._configurationBuilder.SetProperty(applicationKeys.WebRootKey, filepath.Join(path, "wwwroot"))
	t._environment.ApplicationName().Set(name)
	t._environment.ContentRootPath().Set(path)
	t._environment.WebRootPath().Set(filepath.Join(path, "wwwroot"))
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
	value, ok := t._configurationBuilder.GetProperty(key)
	if !ok || value == nil {
		return ""
	}
	text, _ := value.(string)
	return text
}

func (t *WebHostBuilder) AddSetting(key string, value string) {
	t._configurationBuilder.SetProperty(key, value)
}

func (t *WebHostBuilder) UseServer(configure func(context IWebHostBuilderContext, services core.IServiceProvider) server.IServer) IWebHostBuilder {
	if configure == nil {
		panic("configure function cannot be nil")
	}
	return t.ConfigureServices(func(c IWebHostBuilderContext, s ginject.IServiceCollection) {
		s.ReplaceByFactory(core.TypeOf[server.IServer](), func(p core.IServiceProvider) any {
			result := configure(c, p)
			if result == nil {
				panic("custom server factory returned nil")
			}
			serverFeatures := result.Features()
			if serverFeatures == nil {
				panic("custom server returned nil feature collection")
			}
			for _, featureType := range []core.Type{
				core.TypeOf[server.IServerAddressesFeature](),
				core.TypeOf[server.IServerCertificateFeature](),
			} {
				if serverFeatures.Get(featureType) == nil {
					if feature := p.GetService(featureType); feature != nil {
						serverFeatures.Set(featureType, feature)
					}
				}
			}
			return result
		}, ginject.Singleton)
	})
}

func (t *WebHostBuilder) ConfigureBanality(configure func(ctx IWebHostBuilderContext, options *server.Options)) IWebHostBuilder {
	if configure == nil {
		panic("configure function cannot be nil")
	}
	return t.ConfigureServices(func(context IWebHostBuilderContext, services ginject.IServiceCollection) {
		o := core.New[*server.Options]()
		configure(context, o)
		services.ReplaceByFactory(core.TypeOf[*server.Options](), func(provider core.IServiceProvider) any {
			return o
		}, ginject.Singleton)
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
	if len(urls) == 0 {
		panic("at least one server URL is required")
	}
	normalized := make([]string, 0, len(urls))
	seen := make(map[string]struct{}, len(urls))
	for _, v := range urls {
		v = strings.TrimSpace(v)
		if err := validateServerURL(v); err != nil {
			panic(err.Error())
		}
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		normalized = append(normalized, v)
	}
	t.AddSetting(applicationKeys.ServerUrlsKey, strings.Join(normalized, ";"))
	return t
}

const __debug_profile = "__debug_profile"

func (t *WebHostBuilder) UseDebug(environment string) IWebHostBuilder {
	environment = strings.TrimSpace(environment)
	if environment == "" {
		panic("debug environment cannot be empty")
	}
	t._context._debug = true
	t.AddSetting(__debug_profile, environment)
	return t
}

func (t *WebHostBuilder) Build() hosting.IHost {
	t._logger.Information("framework now starting...")
	if t._webHostBuilt {
		panic("cannot build multiple HTTP service instances")
	}
	t._webHostBuilt = true
	completed := false
	defer func() {
		if !completed {
			t.closeConfigurationBuilder()
		}
	}()
	hostServices := t.buildServices()
	appServices := hostServices.Clone()
	provider := hostServices.BuildServiceProvider()
	host := core.New[*WebHost](appServices, provider, t._configurationBuilder, t._configuration, t._logger)
	completed = true
	return host
}

func (t *WebHostBuilder) closeConfigurationBuilder() {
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

func (t *WebHostBuilder) ResolveContentRootPath(contentRootPath string, basePath string) string {
	contentRootPath = strings.TrimSpace(contentRootPath)
	basePath = strings.TrimSpace(basePath)
	if basePath == "" {
		basePath, _ = os.Getwd()
	}
	if absolute, err := filepath.Abs(basePath); err == nil {
		basePath = absolute
	}
	basePath = filepath.Clean(basePath)
	if contentRootPath == "" {
		return basePath
	}
	if filepath.IsAbs(contentRootPath) {
		return filepath.Clean(contentRootPath)
	}
	return filepath.Clean(filepath.Join(basePath, contentRootPath))
}

func (t *WebHostBuilder) buildServices() ginject.IServiceCollection {
	t.prepareEnvironment()
	services := core.New[*ginject.ServiceCollection]()
	ginject.AddSingletonByFactory(func(p core.IServiceProvider) internal.WebHostOptions {
		ctx := ginject.GetRequiredService[*webHostBuilderContext](p)
		wo := core.New[internal.WebHostOptions]()
		wo.ApplicationName = ctx.HostingEnvironment().ApplicationName().Get()
		wo.StartupPackage = ctx.HostingEnvironment().ContentRootPath().Get()
		wo.Environment = ctx.HostingEnvironment().EnvironmentName().Get()
		wo.ContentRootPath = ctx.HostingEnvironment().ContentRootPath().Get()
		wo.WebRootPath = ctx.HostingEnvironment().WebRootPath().Get()
		wo.SuppressStatusMessages = readBoolSetting(t._configuration, applicationKeys.SuppressStatusMessagesKey, false)
		wo.ShutdownTimeout = readDurationSeconds(t._configuration, applicationKeys.ShutdownTimeoutKey, wo.ShutdownTimeout)
		wo.DetailedErrors = readBoolSetting(t._configuration, applicationKeys.DetailedErrorsKey, false)
		wo.PreventHostingStartup = readBoolSetting(t._configuration, applicationKeys.PreventHostingStartupKey, false)
		wo.UseDebugProfile = t._context.Debug()
		return wo
	}, services)
	ginject.AddSingletonByFactory(func(core.IServiceProvider) *internal.WebHostEnvironment {
		return t._environment
	}, services)

	ginject.AddSingletonByFactory(func(p core.IServiceProvider) *webHostBuilderContext {
		t._context._environment = ginject.GetRequiredService[*internal.WebHostEnvironment](p)
		return t._context
	}, services)

	filename := t._context.configurationFile()
	t._configurationBuilder.SetBasePath(t._environment.ContentRootPath().Get())
	t._configurationBuilder.AddJsonFile(filename, false, false)
	t.AddSetting(applicationKeys.DefaultConfigurationFileKey, filename)
	t.AddSetting(applicationKeys.EnvironmentKey, t._environment.EnvironmentName().Get())
	t._configureAppConfigurationBuilder.Invoke(t._context, t._configurationBuilder)
	t._configuration = t._configurationBuilder.Build()
	t._context._configuration = t._configuration
	ginject.AddSingletonByFactory(func(core.IServiceProvider) configuration.IConfiguration {
		return t._configuration
	}, services)
	t._logger.Information("initialize configuration - ok")
	ginject.AddSingletonByFactory(func(provider core.IServiceProvider) internal.AppSettings {
		settings := core.New[internal.AppSettings]()
		configurationProvider := t._configuration.Provider(filename)
		if configurationProvider == nil {
			panic(fmt.Sprintf("configuration provider %q is not available", filename))
		}
		configurationProvider.Bind(&settings)
		if err := settings.Normalize(); err != nil {
			panic("invalid application settings: " + err.Error())
		}
		return settings
	}, services)

	ginject.AddTransient[IApplicationBuilderFactory, *internal.ApplicationBuilderFactory](services)
	ginject.AddSingleton[http.IMiddlewareFactory, *http.MiddlewareFactory](services)
	ginject.AddSingleton[ginject.IServiceProviderFactory, *ginject.DefaultServiceProviderFactory](services)

	ginject.AddSingletonByFactory(func(provider core.IServiceProvider) logging.Options {
		settings := ginject.GetRequiredService[internal.AppSettings](provider)
		options := core.New[*logging.Options]()
		options.SetLevel(settings.Logging.LogLevel)
		return *options
	}, services)

	services.AddTransient(core.TypeOf[logging.ILogger](), core.TypeOf[*logging.Logger]())
	services.AddRuntime(core.TypeOf[*glogging.Logger[any]](), ginject.Singleton)
	t._configureServices.Invoke(t._context, services)
	ginject.AddSingletonByFactory(func(core.IServiceProvider) *internal.ApplicationLifetime {
		return core.New[*internal.ApplicationLifetime]()
	}, services)
	ginject.AddSingletonByFactory(func(p core.IServiceProvider) hosting.IApplicationLifetime {
		return ginject.GetRequiredService[*internal.ApplicationLifetime](p)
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

func (t *WebHostBuilder) prepareEnvironment() {
	environment := t._environment
	previousName := environment.EnvironmentName().Get()
	previousContentRoot := environment.ContentRootPath().Get()
	previousWebRoot := environment.WebRootPath().Get()

	t._configureEnv.Invoke(environment)

	if environment.EnvironmentName().Get() == previousName {
		if value := strings.TrimSpace(t.GetSetting(applicationKeys.EnvironmentKey)); value != "" {
			environment.EnvironmentName().Set(value)
		}
	}
	if strings.TrimSpace(environment.EnvironmentName().Get()) == "" {
		environment.EnvironmentName().Set(internal.Development)
	}

	if environment.ContentRootPath().Get() == previousContentRoot {
		if value := strings.TrimSpace(t.GetSetting(applicationKeys.ContentRootKey)); value != "" {
			environment.ContentRootPath().Set(value)
		}
	}
	if environment.WebRootPath().Get() == previousWebRoot {
		if value := strings.TrimSpace(t.GetSetting(applicationKeys.WebRootKey)); value != "" {
			environment.WebRootPath().Set(value)
		}
	}

	cwd, _ := os.Getwd()
	contentRoot := t.ResolveContentRootPath(environment.ContentRootPath().Get(), cwd)
	if environment.WebRootPath().Get() == previousWebRoot && environment.ContentRootPath().Get() != previousContentRoot {
		environment.WebRootPath().Set(filepath.Join(contentRoot, "wwwroot"))
	}
	environment.ContentRootPath().Set(contentRoot)

	webRoot := strings.TrimSpace(environment.WebRootPath().Get())
	if webRoot == "" {
		webRoot = filepath.Join(contentRoot, "wwwroot")
	} else if !filepath.IsAbs(webRoot) {
		webRoot = filepath.Join(contentRoot, webRoot)
	}
	environment.WebRootPath().Set(filepath.Clean(webRoot))

	applicationName := strings.TrimSpace(environment.ApplicationName().Get())
	if applicationName == "" {
		applicationName = strings.TrimSpace(t.GetSetting(applicationKeys.ApplicationNameKey))
	}
	if applicationName == "" {
		applicationName = filepath.Base(contentRoot)
	}
	if applicationName == "" || applicationName == "." || applicationName == string(filepath.Separator) {
		applicationName = "go-netcore-application"
	}
	environment.ApplicationName().Set(applicationName)

	t.AddSetting(applicationKeys.ApplicationNameKey, applicationName)
	t.AddSetting(applicationKeys.ContentRootKey, contentRoot)
	t.AddSetting(applicationKeys.WebRootKey, environment.WebRootPath().Get())
	t.AddSetting(applicationKeys.EnvironmentKey, environment.EnvironmentName().Get())
	t._context._environment = environment
}

func validateServerURL(raw string) error {
	if raw == "" {
		return fmt.Errorf("server URL cannot be empty")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid server URL %q: %w", raw, err)
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("server URL %q must use http or https", raw)
	}
	if parsed.Host == "" {
		return fmt.Errorf("server URL %q must include a host", raw)
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("server URL %q cannot include credentials, query or fragment", raw)
	}
	if parsed.Path != "" || parsed.RawPath != "" {
		return fmt.Errorf("server URL %q cannot include a path", raw)
	}
	_, port, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		return fmt.Errorf("server URL %q must include a valid port: %w", raw, err)
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return fmt.Errorf("server URL %q has an invalid port", raw)
	}
	return nil
}

func readBoolSetting(configuration configuration.IConfiguration, key string, fallback bool) bool {
	if configuration == nil {
		return fallback
	}
	switch value := lookupConfigurationValue(configuration, key).(type) {
	case bool:
		return value
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(value))
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func readDurationSeconds(configuration configuration.IConfiguration, key string, fallback time.Duration) time.Duration {
	if configuration == nil {
		return fallback
	}
	switch value := lookupConfigurationValue(configuration, key).(type) {
	case int:
		if value > 0 {
			return time.Duration(value) * time.Second
		}
	case int64:
		if value > 0 {
			return time.Duration(value) * time.Second
		}
	case float64:
		if value > 0 {
			return time.Duration(value * float64(time.Second))
		}
	case string:
		value = strings.TrimSpace(value)
		if value == "" {
			return fallback
		}
		if parsed, err := time.ParseDuration(value); err == nil {
			if parsed > 0 {
				return parsed
			}
			return fallback
		}
		if seconds, err := strconv.ParseFloat(value, 64); err == nil && seconds > 0 {
			return time.Duration(seconds * float64(time.Second))
		}
	}
	return fallback
}

func lookupConfigurationValue(configuration configuration.IConfiguration, key string) any {
	if configuration == nil || key == "" {
		return nil
	}
	for _, candidate := range configurationKeyCandidates(key) {
		if value := configuration.Get(candidate); value != nil {
			return value
		}
	}
	return nil
}

func configurationKeyCandidates(key string) []string {
	candidates := []string{key}
	if key != "" {
		candidates = append(candidates, strings.ToUpper(key[:1])+key[1:])
		candidates = append(candidates, strings.ToLower(key))
	}
	return candidates
}
