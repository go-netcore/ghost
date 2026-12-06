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
- `github.com/go-netcore/abs v1.0.2` or a compatible version.
- `github.com/go-netcore/core v1.0.2` or a compatible version.
- `github.com/go-netcore/banality v1.0.1` or a compatible version.
- `github.com/go-netcore/configuration v1.0.1` or a compatible version.
- `github.com/go-netcore/ginject v1.0.1` or a compatible version.
- `github.com/go-netcore/hosting v1.0.1` or a compatible version.
- `github.com/go-netcore/http v1.0.1` or a compatible version.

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
`configuration.IConfigurationBuilder` sources. `ConfigureServices` runs after
configuration is loaded and before the application service provider is built;
`Configure` or `UseStartup` builds the HTTP pipeline.

## Host and Pipeline

The primary `IWebHostBuilder` entry points are:

- `ConfigureEnvironment`: set environment, content-root, and Web-root values.
- `ConfigureLogging`: configure logging.
- `ConfigureServices`: register application services.
- `Configure`: register middleware directly; mutually exclusive with `UseStartup`.
- `UseStartup`: configure services and middleware through `IStartup`; mutually exclusive with `Configure`.
- `ConfigureBanality`: configure the default `banality` HTTP server.
- `UseServer`: replace it with a custom `server.IServer`.
- `UseUrls`: configure one or more `http://host:port` or `https://host:port` addresses.
- `UseDebug`: enable pprof only for a named environment.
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

`Run` blocks the current thread, `RunAsync` returns a task, and `StopAsync`
performs an idempotent shutdown. `UseUrls` and the `urls` configuration value
take precedence over `Server.Hosts`; when all are empty, the host falls back to
`http://localhost:8080`.

## Startup and Lifecycle

`IStartup` separates service registration and pipeline construction from the
builder. `ConfigureServices` runs first, followed by `Configure`.

Startup loads configuration, builds services, starts hosted services and the HTTP
server, then signals `ApplicationStarted` and waits for shutdown or cancellation.
Shutdown stops the server and hosted services, disposes service providers, and
finally signals `ApplicationStopped`. The default shutdown wait is five seconds
and can be changed with `shutdownTimeoutSeconds`.

Treat environment state, configuration, service providers, and middleware
pipelines as read-only after startup. Do not retain an `IHttpContext`,
request-scoped service, or response object after the request completes.

## Standard Library Adapter

`ToStd` adapts an `IHttpContext` to a `net/http.HandlerFunc` so components that
only accept `http.ResponseWriter` and `*http.Request` can be reused:

```go
ghost.ToStd(ctx, func(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("hello"))
})
```

The adapter provides basic capabilities only. Once `http.Hijacker` takes over a
connection, connection state and read/write ordering are the caller's
responsibility.

## Current Limitations

- Configuration uses JSON only; environment variables, command-line arguments,
  layered sources, and encrypted configuration are not built in.
- `IO.IFileProvider.Watch` has no real filesystem monitoring; configuration and
  static-file hot reload require an external implementation.
- pprof endpoints have no authentication and should not be enabled in production
  without network or middleware restrictions.
- Signal handling uses the process-level `IO.SignalMonitor`; running multiple
  WebHosts in one process requires additional isolation.
- A custom server must provide `server.IServerAddressesFeature`, otherwise host
  startup fails explicitly.
- Structured metrics for request duration, status codes, connections, and
  rejection reasons are not provided.
- `ShutdownTimeout` cannot interrupt custom synchronous work that ignores
  cancellation.

## Documentation

- [API reference](https://pkg.go.dev/github.com/go-netcore/ghost)
- [Guide](https://doc.go-netcore.net/ghost)
- [Source repository](https://github.com/go-netcore/ghost)

## License

This project is licensed under the [Apache License 2.0](LICENSE).
