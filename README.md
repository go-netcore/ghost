# GO-NETCORE GHOST

[![Go Reference](https://pkg.go.dev/badge/github.com/go-netcore/ghost.svg)](https://pkg.go.dev/github.com/go-netcore/ghost)
[![Go 1.21+](https://img.shields.io/badge/Go-1.21%2B-00ADD8?logo=go&style=flat-square)](https://go.dev/dl/)
[![Apache-2.0 License](https://img.shields.io/badge/license-Apache--2.0-blue.svg?style=flat-square)](LICENSE)
[![Latest Tag](https://img.shields.io/github/v/tag/go-netcore/ghost.svg?style=flat-square)](https://github.com/go-netcore/ghost/tags)

<div align="left">

中文 | [English](README_EN.md)

</div>

`ghost` 是 GO-NETCORE 的 Web 应用组合根，负责创建 `IWebHostBuilder`、加载宿主配置、构建
依赖注入容器和中间件管线、启动 HTTP 服务器，并管理应用生命周期。默认服务器由 `banality`
提供，请求处理使用 `http` 模块的上下文和中间件抽象。

本模块不实现 HTTP 协议解析、MVC、路由、认证或会话；这些能力通过扩展模块注册到宿主。

## 使用要求

- Go 1.21 或更高版本。
- `github.com/go-netcore/abs v1.0.9` 或兼容版本。
- `github.com/go-netcore/core v1.0.8` 或兼容版本。
- `github.com/go-netcore/banality v1.0.3` 或兼容版本。
- `github.com/go-netcore/configuration v1.0.7` 或兼容版本。
- `github.com/go-netcore/ginject v1.0.8` 或兼容版本。
- `github.com/go-netcore/hosting v1.0.5` 或兼容版本。
- `github.com/go-netcore/http v1.0.7` 或兼容版本。
- `github.com/go-netcore/logging v1.0.6` 或兼容版本。

## 安装

```bash
go get github.com/go-netcore/ghost@latest
```

## 快速开始

下面的程序创建默认 WebHostBuilder，切换到开发环境并配置监听地址：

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

运行结果：

```text
http://127.0.0.1:8080
```

快速开始只验证 Builder 配置，不会启动服务器。完整宿主还需要配置文件以及 `Configure` 或
`UseStartup` 提供的应用管线。

## 应用配置

默认环境为 `development`，读取内容根目录下的 `app.dev.json`；其他环境读取 `app.json`。
默认要求配置文件存在。一个最小文件如下：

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

使用 `ConfigureAppConfiguration` 可添加其他 `configuration.IConfigurationBuilder` 数据源。
Builder 的 `ConfigureServices` 在配置加载后、应用服务提供器构建前执行；`Configure` 或
`UseStartup` 提供请求管线定义，并在 `Run`/`RunAsync` 启动宿主时构建管线。

## 宿主与管线

`IWebHostBuilder` 的主要入口：

- `ConfigureEnvironment`：配置宿主环境，包括环境名、应用名、内容根目录和 Web 根目录。
- `ConfigureLogging`：配置并替换由配置 `Logging` 段生成的 `logging.Options`。
- `ConfigureServices`：注册应用依赖。
- `Configure`：直接注册中间件管线，与 `UseStartup` 互斥。
- `UseStartup`：用实现 `IStartup` 的对象注册服务和管线，与 `Configure` 互斥。
- `ConfigureBanality`：配置默认的 `banality` HTTP 服务器。
- `UseServer`：替换为自定义 `server.IServer` 实现；自定义服务器必须返回非 nil 的 Feature
  集合，地址 Feature 可由 server 提供或由 DI 补齐。
- `UseUrls`：配置一个或多个 http/https 监听地址；地址必须包含有效端口，不允许路径、查询串、
  片段或凭据，重复地址会被忽略。
- `UseDebug`：在当前环境匹配指定环境名（不区分大小写）时启用内置 pprof 调试端点；该内置分支
  位于用户管线之前。
- `Build`：构建 `hosting.IHost`；同一个 Builder 只能构建一次。

完整宿主的基本结构：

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

`UseDebug` 仅在当前环境匹配指定环境名时启用内置 pprof 端点。该内置分支注册在用户管线
之前，不会经过认证、授权、日志或 CORS 等用户中间件。生产环境不应启用调试端点；在受信任
环境中启用时，也应在网络层限制访问。

pprof 应作为可配置顺序的中间件/分支注册在用户管线内；若不想对所有可达网络客户端暴露，
应将其注册在安全中间件（如 `UseAuthentication`、`UseAuthorization`）之后。

`Run` 阻塞当前线程直到宿主停止，不调用 `os.Exit`，也不返回任务错误。`RunAsync` 接受外部
取消令牌并返回任务；该任务会传播 HTTP 服务器任务的终态错误，hosted service 启动失败则记录
错误并触发停机，不会单独作为 `RunAsync` 的错误返回，进程入口可据此决定是否退出。
`StopAsync` 触发幂等关闭。服务器地址优先使用 `UseUrls` 或配置中的 `urls`，否则使用
`Server.Hosts`；都没有时回退到 `http://localhost:8080`。

## Startup 与生命周期

`IStartup` 把服务注册和管线配置从 Builder 中拆分。下面的示例通过 `UseStartup` 注册一个
`Startup`：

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

`UseStartup` 与 `Configure` 互斥。构建和启动分两个阶段完成：

- `Build`：处理环境配置与配置源、构建宿主依赖容器、执行 `IStartup.ConfigureServices`，并构建
  应用依赖容器。
- `Run` / `RunAsync`：解析服务器并准备监听地址、执行 `IStartup.Configure` 构建请求管线、
  启动 hosted services 与 HTTP 服务器；等待 hosted services 启动完成后，如果服务器未提前退出
  或失败且宿主未请求停止，再通知 `ApplicationStarted`，随后等待停机信号或取消。

关闭时依次尝试停止 HTTP 服务器和 hosted services；最终清理会关闭配置构建器、释放应用和宿主
服务提供器，最后通知 `ApplicationStopped`。`shutdownTimeoutSeconds` 默认值为 5 秒，但分别
应用于每个组件：HTTP 服务器与 hosted services 各自拥有独立的停机等待时间，因此两者都超时时，
停机尝试最长约为 10 秒。组件停机超时后，宿主会取消该组件的 stop token 并记录警告；
`StopAsync` 在停机尝试结束后返回，但配置构建器关闭、服务容器释放和 `ApplicationStopped` 会
延迟到所有未完成停止任务真正结束后执行。若组件永久不响应取消，最终清理不会完成，需要由上层
强制终止进程。

宿主环境、配置对象、依赖容器和中间件管线应在启动后视为只读。不要在请求结束后继续持有
`IHttpContext`、请求级服务或响应对象。

## 标准库请求适配

`ghost.FromStd` 将标准库请求转换为框架 `IHttpContext`：

```go
context := ghost.FromStd(w, r, featuresBuilder)
```

调用方需要提供 `http.IHttpFeaturesBuilder[TCache]`，由它从标准库请求构建框架
Features。`w`、`r`、`builder` 任一为 `nil` 时 `FromStd` 会 panic；构建失败时，`FromStd`
会写入纯文本错误响应并返回 `nil`。

反向转换由 `abs/http.IHttpContext.ToStd` 提供；该契约由 `abs/http` 定义、由
`http` 模块实现，响应生命周期规则属于对应模块，`ghost` 文档不重复定义。

## 当前限制

- 内置配置源仅读取 JSON 配置文件；环境变量、命令行或加密配置需自定义数据源。
- 默认宿主环境的 `IO.IFileProvider.Watch` 返回永不变化的 token，且默认
  `app.json`/`app.dev.json` 以 `reloadOnChange=false` 加载；配置热更新需通过
  `ConfigureAppConfiguration` 添加可监听数据源，静态文件监听需单独实现。
- 内置 `UseDebug` 注册的 pprof 端点没有认证且位于用户管线之前；需要中间件保护时，应在用户
  管线内将 pprof 作为中间件/分支注册在安全中间件之后，或通过网络层隔离。
- 信号监听使用进程级 `IO.SignalMonitor`；同一进程运行多个 WebHost 时需要额外隔离。
- 自定义 server 必须返回非 nil 的 Feature 集合；地址 Feature 可由 server 本身提供或由 DI
  补齐，仍未提供时宿主启动失败。
- 缺少请求耗时、状态码、连接数、拒绝原因等结构化运行指标。
- `ShutdownTimeout` 不能强制中断不响应取消的自定义同步调用；若组件永不返回，服务容器不会释放，需要上层强制退出进程。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/ghost)
- [指南](https://doc.go-netcore.net/cn/ghost)
- [源码仓库](https://github.com/go-netcore/ghost)

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
