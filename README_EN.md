# GO-NETCORE GHOST

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/ghost.svg)](https://pkg.go.dev/github.com/go-netcore/ghost)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/ghost.svg?style=flat-square)](https://github.com/go-netcore/ghost/tags)

<div align="left">

[中文](README.md) | English

</div>

`ghost` is the Web application composition root for GO-NETCORE. It creates an
`IWebHostBuilder`, loads host configuration, builds the dependency-injection
container and middleware pipeline, starts the HTTP server, and manages the
application lifecycle. The default server is provided by `banality`, and request
processing uses the `http` module's context and middleware abstractions.

The module does not implement HTTP parsing, MVC, routing, authentication, or
sessions. Those capabilities are registered into the host by extension modules.

## Requirements

- Go 1.21 or later.
- `github.com/go-netcore/abs v1.0.9` or a compatible version.
- `github.com/go-netcore/core v1.0.8` or a compatible version.
- `github.com/go-netcore/banality v1.0.3` or a compatible version.
- `github.com/go-netcore/configuration v1.0.7` or a compatible version.
- `github.com/go-netcore/ginject v1.0.8` or a compatible version.
- `github.com/go-netcore/hosting v1.0.5` or a compatible version.
- `github.com/go-netcore/http v1.0.7` or a compatible version.
- `github.com/go-netcore/logging v1.0.6` or a compatible version.

## Installation

```bash
go get github.com/go-netcore/ghost@latest
```

## Quick Start

The program below creates the default WebHostBuilder, selects the development
environment, and configures a listening URL:

```go
package main

import (
	"fmt"

	"github.com/go-netcore/ghost"
	"github.com/go-netcore/ghost/applicationKeys"
)

func main() {
	builder := ghost.CreateDefaultWebHostBuilder()
	builder.ConfigureEnvironment(func(environment ghost.IWebHostEnvironment) {
		environment.EnvironmentName().Set("development")
	})
	builder.UseUrls("http://127.0.0.1:8080")

	fmt.Println(builder.GetSetting(applicationKeys.ServerUrlsKey))
}
```

Output:

```text
http://127.0.0.1:8080
```

The quick start validates builder configuration only and does not start a
server. A complete host also needs a configuration file and an application
pipeline supplied by `Configure` or `UseStartup`.

## Application Configuration

The default environment is `development`, which reads `app.dev.json` from the
content root. Other environments read `app.json`. The selected file is required
by default. A minimal file is:

```json
{
  "Logging": {
    "LogLevel": "INFO"
  },
  "Server": {
    "Hosts": [
      {
        "Scheme": "http",
        "Address": "0.0.0.0",
        "Port": 8080
      }
    ],
    "Certificate": {
      "Cert": "",
      "Key": ""
    }
  }
}
```

Use `ConfigureAppConfiguration` to add other
`configuration.IConfigurationBuilder` sources. Builder-level `ConfigureServices`
runs after configuration is loaded and before the application service provider is
built. `Configure` or `UseStartup` supplies the request pipeline definition, which
is built when `Run` or `RunAsync` starts the host.

## Host and Pipeline

The primary `IWebHostBuilder` entry points are:

- `ConfigureEnvironment`: configure the hosting environment (environment name, application name, content root, and Web root).
- `ConfigureLogging`: configure and replace the `logging.Options` produced from the `Logging` configuration section.
- `ConfigureServices`: register application services.
- `Configure`: register middleware directly; mutually exclusive with `UseStartup`.
- `UseStartup`: configure services and middleware through `IStartup`; mutually exclusive with `Configure`.
- `ConfigureBanality`: configure the default `banality` HTTP server.
- `UseServer`: replace it with a custom `server.IServer`; the custom server must return a non-nil feature collection, and the addresses feature may be supplied by the server or populated from DI.
- `UseUrls`: configure one or more http/https listening URLs; each URL must contain a valid port and cannot include a path, query, fragment, or credentials; duplicate URLs are ignored.
- `UseDebug`: enable the built-in pprof endpoint when the current environment matches the named environment (case-insensitively); the built-in branch runs before the user pipeline.
- `Build`: build the `hosting.IHost`; a builder can build only once.

A complete host has this shape:

```go
host := ghost.CreateDefaultWebHostBuilder().
	ConfigureServices(func(ctx ghost.IWebHostBuilderContext, services ginject.IServiceCollection) {
		// register application services
	}).
	Configure(func(app http.IApplicationBuilder, ctx ghost.IWebHostBuilderContext) {
		app.Run(func(ctx http.IHttpContext) threading.Task {
			return ctx.Response().WriteAsync("hello", "text/plain", "utf-8", ctx.RequestAborted().Get())
		})
	}).
	Build()

host.Run()
```

Register pprof as a configurable-order middleware or branch in the application
pipeline. If pprof must not be exposed to all reachable network clients, register
it after the security middleware (such as `UseAuthentication` and
`UseAuthorization`).

`UseDebug` enables the built-in pprof endpoint only when the current environment
matches the named debug environment. The built-in branch is registered before the
user pipeline and is not protected by user middleware such as authentication,
authorization, logging, or CORS. Leave pprof disabled in production, and restrict
it at the network layer when it is enabled in a trusted environment.

`Run` blocks the current thread until the host stops, does not call `os.Exit`, and
does not surface task errors. `RunAsync` accepts an external cancellation token
and returns a task that propagates terminal errors from the HTTP server task; a
hosted-service startup failure is logged and triggers shutdown instead of being
returned separately by `RunAsync`, allowing the process entry point to decide
whether to exit. `StopAsync` performs an idempotent shutdown. `UseUrls` and the
`urls` configuration value take precedence over `Server.Hosts`; when all are
empty, the host falls back to `http://localhost:8080`.

## Startup and Lifecycle

`IStartup` separates service registration and pipeline construction from the
builder. The example below registers a `Startup` through `UseStartup`:

```go
package main

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ghost"
	"github.com/go-netcore/ginject"
)

type GreetingService struct {
	Message string
}

type Startup struct{}

func (s *Startup) ConfigureServices(services ginject.IServiceCollection, _ ghost.IWebHostBuilderContext) {
	ginject.AddSingletonByFactory(func(core.IServiceProvider) *GreetingService {
		return &GreetingService{Message: "hello"}
	}, services)
}

func (s *Startup) Configure(app http.IApplicationBuilder, _ ghost.IWebHostBuilderContext) {
	greeting := ginject.GetRequiredService[*GreetingService](app.ApplicationServices().Get())
	app.Run(func(ctx http.IHttpContext) threading.Task {
		return ctx.Response().WriteAsync(greeting.Message, "text/plain", "utf-8", ctx.RequestAborted().Get())
	})
}

func main() {
	ghost.CreateDefaultWebHostBuilder().
		UseStartup(&Startup{}).
		Build().
		Run()
}
```

`UseStartup` is mutually exclusive with `Configure`. Construction and startup
happen in two stages:

- `Build`: processes environment configuration and configuration sources, builds
  the hosting service provider, runs `IStartup.ConfigureServices`, and builds the
  application service provider.
- `Run` / `RunAsync`: resolves the server and listening addresses, builds the
  request pipeline through `IStartup.Configure`, starts hosted services and the HTTP
  server, waits for hosted-service startup, and signals `ApplicationStarted` if the
  server has not exited or failed and the host has not requested shutdown; it then
  waits for shutdown or cancellation.

Shutdown stops the HTTP server and hosted services in turn; final cleanup closes the
configuration builder, disposes the application and hosting service providers, and
finally signals `ApplicationStopped`. `shutdownTimeoutSeconds` defaults to five
seconds and applies to each component independently: the HTTP server and hosted
services each receive their own shutdown wait, so if both time out, the shutdown
attempt can take up to about ten seconds. When a component exceeds the timeout,
the host cancels its stop token and logs a warning; `StopAsync` returns after the
shutdown attempt while closing the configuration builder, provider disposal, and
`ApplicationStopped` wait until all outstanding stop tasks finish. If a component
never returns, final cleanup never completes and the caller must terminate the
process.

Treat the hosting environment, configuration, service providers, and middleware
pipelines as read-only after startup. Do not retain an `IHttpContext`,
request-scoped service, or response object after the request completes.

## Standard Library Request Adapter

`ghost.FromStd` converts a standard library request into a framework
`IHttpContext`:

```go
context := ghost.FromStd(w, r, featuresBuilder)
```

The caller supplies `http.IHttpFeaturesBuilder[TCache]` to build framework
features from a standard library request. `FromStd` panics when `w`, `r`, or
`builder` is nil. If feature construction fails, `FromStd` writes a plain-text
error response and returns `nil`.

The reverse conversion is the `abs/http.IHttpContext.ToStd` contract. It is
defined by `abs/http`, implemented by the `http` module, and its response
lifecycle rules belong to those modules; the `ghost` documentation does not
redefine them.

## Current Limitations

- The built-in configuration source reads JSON files only; environment-variable,
  command-line, and encrypted configuration sources are not provided.
- `IO.IFileProvider.Watch` on the default hosting-environment file providers returns
  a token that never changes, and the default `app.json`/`app.dev.json` source is
  loaded with `reloadOnChange=false`;
  enable configuration reload by adding a watch-capable source through
  `ConfigureAppConfiguration`, and implement static-file watching separately.
- The built-in `UseDebug` pprof endpoint has no authentication and runs before the
  user pipeline; to protect it with middleware, register pprof as a middleware or
  branch after the security middleware in the user pipeline, or isolate it at the
  network layer.
- Signal handling uses the process-level `IO.SignalMonitor`; running multiple
  WebHosts in one process requires additional isolation.
- A custom server must return a non-nil feature collection; the server addresses
  feature may be supplied by the server or populated from DI, and host startup
  fails if it remains unavailable.
- Structured metrics for request duration, status codes, connections, and
  rejection reasons are not provided.
- `ShutdownTimeout` cannot interrupt custom synchronous work that ignores
  cancellation; such a component can prevent final cleanup and requires
  process-level termination.

## Documentation

- [API reference](https://pkg.go.dev/github.com/go-netcore/ghost)
- [Guide](https://doc.go-netcore.net/ghost)
- [Source repository](https://github.com/go-netcore/ghost)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
