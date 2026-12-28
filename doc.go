// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

// Package ghost provides the Web application composition root for GO-NETCORE.
//
// ghost creates an IWebHostBuilder, loads host configuration, builds the
// dependency-injection container and middleware pipeline, starts an HTTP server,
// and manages the application lifecycle. The default server is provided by
// banality. Applications can replace it with any server.IServer implementation.
//
// The package does not implement HTTP parsing, MVC, routing, authentication, or
// sessions. Those capabilities are supplied by extension modules registered into
// the host.
//
// # Requirements
//
// Go 1.21 or later, github.com/go-netcore/abs v1.0.9 or a compatible version,
// github.com/go-netcore/core v1.0.8 or a compatible version,
// github.com/go-netcore/banality v1.0.3 or a compatible version,
// github.com/go-netcore/configuration v1.0.7 or a compatible version,
// github.com/go-netcore/ginject v1.0.8 or a compatible version,
// github.com/go-netcore/hosting v1.0.5 or a compatible version,
// github.com/go-netcore/http v1.0.7 or a compatible version, and
// github.com/go-netcore/logging v1.0.6 or a compatible version are required.
//
// # Configuration
//
// The default environment is development, which reads app.dev.json from the
// content root. Other environments read app.json. The selected file is required
// by default. A minimal file contains the following values:
//
//	{
//	  "Logging": {"LogLevel": "INFO"},
//	  "Server": {
//	    "Hosts": [{"Scheme": "http", "Address": "0.0.0.0", "Port": 8080}],
//	    "Certificate": {"Cert": "", "Key": ""}
//	  }
//	}
//
// ConfigureAppConfiguration can add other configuration.IConfigurationBuilder
// sources. ConfigureLogging replaces the default logging.Options produced from
// the Logging configuration section. ConfigureServices runs after configuration
// is loaded and before the application service provider is built.
//
// # Building a host
//
// CreateDefaultWebHostBuilder creates a builder rooted at the current working
// directory. Configure the builder, then call Build to obtain a hosting.IHost:
//
//	builder := ghost.CreateDefaultWebHostBuilder()
//	builder.ConfigureEnvironment(func(environment ghost.IWebHostEnvironment) {
//		environment.EnvironmentName().Set("development")
//	})
//	builder.ConfigureServices(func(
//		ctx ghost.IWebHostBuilderContext,
//		services ginject.IServiceCollection,
//	) {
//		// register application services
//	})
//	builder.Configure(func(app http.IApplicationBuilder, ctx ghost.IWebHostBuilderContext) {
//		app.Run(func(ctx http.IHttpContext) threading.Task {
//			return ctx.Response().WriteAsync(
//				"hello", "text/plain", "utf-8", ctx.RequestAborted().Get(),
//			)
//		})
//	})
//	host := builder.Build()
//	host.Run()
//
// Configure and UseStartup are mutually exclusive. Configure registers pipeline
// middleware directly; UseStartup delegates both service registration and
// pipeline construction to an IStartup implementation. A WebHostBuilder can call
// Build only once.
//
// # Environment and files
//
// IWebHostEnvironment exposes the environment name, application name, content
// root, Web root, and their file providers. ContentRootPath is normalized before
// use. The default Web root is <content-root>/wwwroot. IsDevelopment,
// IsProduction, and IsEnvironment compare names case-insensitively.
//
// The default environment file providers restrict file access to their configured
// roots, including symlink resolution. Their Watch methods return tokens that
// never change, and the default app.json/app.dev.json source is loaded with reload
// disabled. Enable configuration reload through ConfigureAppConfiguration with a
// watch-capable source, and provide static-file watching separately.
//
// # Servers and addresses
//
// ConfigureBanality configures the default banality server. UseServer replaces it
// with a custom server.IServer. A custom server must return a non-nil feature
// collection; if its address or certificate feature is absent, UseServer tries to
// copy that feature from the dependency-injection container. Host startup fails
// if the server addresses feature is still unavailable; the host itself does not
// require the certificate feature. UseUrls accepts one or more http or https URLs
// with an explicit port in the range 1-65535 and rejects paths, queries, fragments,
// and credentials. Server addresses from UseUrls or the urls configuration value
// take precedence over Server.Hosts. If no address is configured, the host falls
// back to http://localhost:8080. HTTPS certificates are read from
// Server.Certificate.
//
// # Lifecycle and concurrency
//
// Build applies environment and configuration sources, builds the hosting service
// provider, runs IStartup.ConfigureServices, and builds the application service
// provider. Run and RunAsync resolve the server and listening addresses, build the
// request pipeline through IStartup.Configure, start hosted services and the HTTP
// server, wait for hosted-service startup, and signal ApplicationStarted if the
// host has not already stopped or failed.
//
// Run starts the host and blocks the current thread until the host stops; it does
// not call os.Exit and does not surface task errors. RunAsync accepts an external
// cancellation token and returns a task that propagates terminal errors from the
// HTTP server task. A hosted-service startup failure is logged and triggers
// shutdown rather than being returned separately by RunAsync. StopAsync requests
// an idempotent shutdown. Shutdown stops the HTTP server and hosted services,
// closes the configuration builder, disposes application and hosting service
// providers, and finally notifies ApplicationStopped.
//
// The shutdownTimeoutSeconds setting defaults to five seconds and applies to each
// component independently. The HTTP server and hosted services each receive their
// own shutdown wait, so the shutdown attempt can take up to about ten seconds when
// both time out. When a component exceeds the timeout, the host cancels its stop
// token and records a warning. Closing the configuration builder, disposing the
// service providers, and notifying ApplicationStopped are deferred until all
// outstanding stop tasks finish, and StopAsync returns after the shutdown attempt
// rather than waiting indefinitely.
// A component that never returns prevents final cleanup and must be terminated by
// the caller at process level. The host responds to SIGHUP, SIGINT, SIGTERM, and
// SIGQUIT through the process-level IO.SignalMonitor.
//
// Complete environment, configuration, dependency, and pipeline setup before
// starting the host. Treat those objects as read-only after startup. Do not retain
// an IHttpContext, request-scoped service, or response object after the request
// completes.
//
// # Standard library integration
//
// FromStd converts a standard library request into a framework IHttpContext. The
// caller supplies IHttpFeaturesBuilder[TCache] to build the framework features.
// FromStd panics when w, r, or builder is nil; when feature construction fails, it
// writes a plain-text error response and returns nil. The reverse conversion is
// the IHttpContext.ToStd contract defined by github.com/go-netcore/abs/http and
// implemented by the http module; ghost does not redefine that method's
// response-lifecycle rules.
//
// # Debugging
//
// pprof should be registered as a middleware or branch in the application
// pipeline so its ordering can be configured explicitly. If pprof must not be
// reachable by every network client, register it after the authentication and
// authorization middleware.
//
// UseDebug enables the built-in pprof endpoint only when the current environment
// matches the configured debug environment. The built-in branch is registered
// before the user pipeline, so it has no built-in authentication and does not
// run application middleware such as authentication, authorization, logging, or
// CORS. Leave it disabled in production and isolate it at the network layer
// when it is enabled in a trusted environment.
//
// # Current limitations
//
// The built-in configuration source reads JSON files only; environment-variable,
// command-line, and encrypted configuration sources are not provided. The
// default environment file providers do not watch the filesystem, and the default
// app configuration file is loaded with reload disabled. Enable configuration reload
// through ConfigureAppConfiguration and implement static-file watching separately.
// Structured runtime metrics and multi-host signal isolation are not provided. A
// custom server must return a non-nil feature collection; the server addresses
// feature may be supplied by the server or populated from DI, and host startup
// fails if it remains unavailable. A WebHostBuilder is single-use, and
// ShutdownTimeout cannot cancel code that ignores its cancellation token.
//
// # Core Objects
//
//	IWebHostBuilder
//	WebHostBuilder
//	WebHost
//	IWebHostEnvironment
//	IWebHostBuilderContext
//	IStartup
//	CreateDefaultWebHostBuilder
//	FromStd
package ghost
