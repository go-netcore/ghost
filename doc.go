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
// Go 1.21 or later, github.com/go-netcore/abs v1.0.2 or a compatible version,
// github.com/go-netcore/core v1.0.2 or a compatible version,
// github.com/go-netcore/banality v1.0.1 or a compatible version,
// github.com/go-netcore/configuration v1.0.1 or a compatible version,
// github.com/go-netcore/ginject v1.0.1 or a compatible version,
// github.com/go-netcore/hosting v1.0.1 or a compatible version, and
// github.com/go-netcore/http v1.0.1 or a compatible version are required.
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
// sources. ConfigureLogging replaces logging.Options. ConfigureServices runs
// after configuration is loaded and before the application service provider is
// built.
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
// FileProvider restricts file access to its configured root, including symlink
// resolution. Watch is a compatibility interface and does not provide live
// filesystem notifications; configuration and static-file hot reload require an
// external implementation.
//
// # Servers and addresses
//
// ConfigureBanality configures the default banality server. UseServer replaces it
// with a custom server.IServer and verifies that the server feature collection
// and required address/certificate features are available. UseUrls accepts one
// or more absolute http or https URLs with an explicit host and port. Server
// addresses from UseUrls or the urls configuration value take precedence over
// Server.Hosts. If no address is configured, the host falls back to
// http://localhost:8080. HTTPS certificates are read from Server.Certificate.
//
// # Lifecycle and concurrency
//
// Run starts the host and blocks the current thread. RunAsync returns a task and
// accepts an external cancellation token. StopAsync requests an idempotent
// shutdown. The startup sequence is configuration, service construction, hosted
// service start, HTTP server start, and ApplicationStarted notification. Shutdown
// stops the server and hosted services, disposes application and hosting service
// providers, and finally notifies ApplicationStopped.
//
// The default shutdown wait is five seconds and is configurable with the
// shutdownTimeoutSeconds setting. A component that ignores cancellation cannot be
// forcibly interrupted by that timeout. The host responds to SIGHUP, SIGINT,
// SIGTERM, and SIGQUIT through the process-level IO.SignalMonitor.
//
// Complete environment, configuration, dependency, and pipeline setup before
// starting the host. Treat those objects as read-only after startup. Do not retain
// an IHttpContext, request-scoped service, or response object after the request
// completes.
//
// # Standard library integration
//
// ToStd adapts an IHttpContext to a net/http.HandlerFunc for components that only
// accept http.ResponseWriter and *http.Request. The adapter supports basic HTTP
// behavior; after a handler takes over http.Hijacker, connection state and
// read/write ordering are the caller's responsibility. The adapted request
// context follows request cancellation and host shutdown.
//
// # Debugging
//
// UseDebug enables the pprof endpoint only when the current environment matches
// the configured debug environment. The endpoint has no built-in authentication
// and should be protected or left disabled in production.
//
// # Current limitations
//
// Configuration is JSON-only and has no environment-variable, command-line,
// layered-source, or encryption support. File watching, hot reload, structured
// runtime metrics, and multi-host signal isolation are not provided. Custom
// servers must supply server.IServerAddressesFeature and a non-nil feature
// collection. A WebHostBuilder is single-use, and ShutdownTimeout cannot cancel
// code that ignores its cancellation token.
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
//	ToStd
package ghost
