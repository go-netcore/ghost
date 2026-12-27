// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"github.com/go-netcore/abs/hosting"
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/server"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/ginject"
)

// IWebHostBuilder is abstraction of web host builder.
type IWebHostBuilder interface {
	// ConfigureEnvironment configures the hosting environment, including the
	// environment name, application name, content root, and Web root.
	ConfigureEnvironment(f func(env IWebHostEnvironment)) IWebHostBuilder
	// ConfigureAppConfiguration configure the configuration of the
	// application.
	ConfigureAppConfiguration(func(context IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder)) IWebHostBuilder
	// ConfigureServices configure the services that the application
	// depends on.
	ConfigureServices(func(context IWebHostBuilderContext, services ginject.IServiceCollection)) IWebHostBuilder
	// ConfigureLogging configures logging.Options. The supplied configuration runs
	// when the options are resolved and replaces the default logging.Options
	// produced from the 'Logging' configuration section.
	ConfigureLogging(func(options *logging.Options)) IWebHostBuilder
	// Configure registers the application request pipeline and is mutually
	// exclusive with UseStartup.
	Configure(func(app http.IApplicationBuilder, wbc IWebHostBuilderContext)) IWebHostBuilder
	// GetSetting get the parameters of the specified key during the
	// application configuration phase.
	GetSetting(string) string
	// AddSetting add the parameters of the specified key during the
	// application configuration phase.
	AddSetting(key string, value string)
	// UseServer replaces the default server with a custom server.IServer. The
	// factory must return a non-nil server whose Features collection is non-nil.
	// If the address or certificate feature is absent, UseServer tries to copy it
	// from the dependency-injection container. Host startup fails if the server
	// addresses feature is still unavailable; the host itself does not require the
	// certificate feature.
	UseServer(configure func(context IWebHostBuilderContext, services core.IServiceProvider) server.IServer) IWebHostBuilder
	// UseServiceProviderFactory replace the default DI container factory
	// with a custom factory to replace the default DI container.
	UseServiceProviderFactory(factory ginject.IServiceProviderFactory) IWebHostBuilder
	// ConfigureBanality configure options of default HTTP server 'banality'.
	ConfigureBanality(configure func(ctx IWebHostBuilderContext, options *server.Options)) IWebHostBuilder
	// UseStartup registers an IStartup implementation as the application startup.
	// It is mutually exclusive with Configure.
	UseStartup(startup IStartup) IWebHostBuilder
	// UseUrls configures one or more http or https listening URLs. Each URL must
	// include a port in the range 1-65535 and cannot contain a path, query, fragment,
	// or credentials. Hostnames, IP literals, and empty-host bind forms are
	// accepted, and duplicate URLs are ignored.
	UseUrls(urls ...string) IWebHostBuilder
	// UseDebug enables the built-in pprof endpoint when the current environment
	// matches environment using a case-insensitive comparison. environment must
	// not be empty. The built-in branch runs before the user pipeline; if pprof must
	// be ordered within the pipeline or protected from all reachable network
	// clients, register it as a middleware or branch after the security middleware
	// instead.
	UseDebug(environment string) IWebHostBuilder
	// Build builds a hosting.IHost for the application. A builder can be built only
	// once.
	Build() hosting.IHost
}
