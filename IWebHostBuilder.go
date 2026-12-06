// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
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
	// ConfigureEnvironment configure the environment variables of
	// the host.
	ConfigureEnvironment(f func(env IWebHostEnvironment)) IWebHostBuilder
	// ConfigureAppConfiguration configure the configuration of the
	// application.
	ConfigureAppConfiguration(func(context IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder)) IWebHostBuilder
	// ConfigureServices configure the services that the application
	// depends on.
	ConfigureServices(func(context IWebHostBuilderContext, services ginject.IServiceCollection)) IWebHostBuilder
	// ConfigureLogging configure options of logger for application.
	//
	// Call this method
	ConfigureLogging(func(options *logging.Options)) IWebHostBuilder
	// Configure processing pipeline for the application.
	//
	// Calling this method will overwrite the configuration of the
	// 'logging' section in the configuration file。
	Configure(func(app http.IApplicationBuilder, wbc IWebHostBuilderContext)) IWebHostBuilder
	// GetSetting get the parameters of the specified key during the
	// application configuration phase.
	GetSetting(string) string
	// AddSetting add the parameters of the specified key during the
	// application configuration phase.
	AddSetting(key string, value string)
	// UseServer configure the application to use a custom HTTP server
	// that implements IServer.
	UseServer(configure func(context IWebHostBuilderContext, services core.IServiceProvider) server.IServer) IWebHostBuilder
	// UseServiceProviderFactory replace the default DI container factory
	// with a custom factory to replace the default DI container.
	UseServiceProviderFactory(factory ginject.IServiceProviderFactory) IWebHostBuilder
	// ConfigureBanality configure options of default HTTP server 'banality'.
	ConfigureBanality(configure func(ctx IWebHostBuilderContext, options *server.Options)) IWebHostBuilder
	// UseStartup use the custom startup class to configure the
	// application, it must be implementation of IStartup.
	UseStartup(startup IStartup) IWebHostBuilder
	// UseUrls configure HTTP host address for the application,
	// allow simultaneous listening of multiple addresses.
	//
	// Format must be 'scheme://IP_address:port'
	UseUrls(urls ...string) IWebHostBuilder
	// UseDebug enables the pprof tool in specified environment.
	UseDebug(environment string) IWebHostBuilder
	// Build a hosting.IHost instance for the application.
	Build() hosting.IHost
}
