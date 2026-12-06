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
- `github.com/go-netcore/abs v1.0.2` 或兼容版本。
- `github.com/go-netcore/core v1.0.2` 或兼容版本。
- `github.com/go-netcore/banality v1.0.1` 或兼容版本。
- `github.com/go-netcore/configuration v1.0.1` 或兼容版本。
- `github.com/go-netcore/ginject v1.0.1` 或兼容版本。
- `github.com/go-netcore/hosting v1.0.1` 或兼容版本。
- `github.com/go-netcore/http v1.0.1` 或兼容版本。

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
`ConfigureServices` 在配置加载后、应用服务提供器构建前执行；`Configure` 或 `UseStartup`
负责构建 HTTP 管线。

## 宿主与管线

`IWebHostBuilder` 的主要入口：

- `ConfigureEnvironment`：设置环境名、内容根目录和 Web 根目录。
- `ConfigureLogging`：配置日志级别。
- `ConfigureServices`：注册应用依赖。
- `Configure`：直接注册中间件管线，与 `UseStartup` 互斥。
- `UseStartup`：用实现 `IStartup` 的对象注册服务和管线，与 `Configure` 互斥。
- `ConfigureBanality`：配置默认的 `banality` HTTP 服务器。
- `UseServer`：替换为自定义 `server.IServer` 实现。
- `UseUrls`：配置一个或多个 `http://host:port`、`https://host:port` 地址。
- `UseDebug`：仅在指定环境启用 pprof 调试端点。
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

`Run` 阻塞当前线程；`RunAsync` 返回任务；`StopAsync` 触发幂等关闭。服务器地址优先使用
`UseUrls` 或配置中的 `urls`，否则使用 `Server.Hosts`；都没有时回退到
`http://localhost:8080`。

## Startup 与生命周期

`IStartup` 把服务注册和管线配置从 Builder 中拆分。`ConfigureServices` 先执行，随后
`Configure` 构建请求管线。

宿主启动顺序为：加载配置、构建服务、启动 hosted services、启动 HTTP 服务器、通知
`ApplicationStarted`、等待停机信号或取消；关闭时停止服务器和 hosted services、释放服务和
宿主容器，最后通知 `ApplicationStopped`。默认停机等待上限为 5 秒，可通过
`shutdownTimeoutSeconds` 调整。

环境变量、配置对象、依赖容器和中间件管线应在启动后视为只读。不要在请求结束后继续持有
`IHttpContext`、请求级服务或响应对象。

## 标准库适配

`ToStd` 将 `IHttpContext` 适配为 `net/http.HandlerFunc`，便于复用只接受标准库
`http.ResponseWriter` 和 `*http.Request` 的组件：

```go
ghost.ToStd(ctx, func(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("hello"))
})
```

适配对象只支持基础能力；接管 `http.Hijacker` 后，连接状态和读写顺序由调用方负责。

## 当前限制

- 配置文件仅使用 JSON，不支持环境变量、命令行、分层配置源或配置加密。
- `IO.IFileProvider.Watch` 没有真实文件系统监听；配置热更新和静态文件监听需外部实现。
- 默认 pprof 端点没有认证，生产环境不应启用，或必须在网关/中间件层限制来源和身份。
- 信号监听使用进程级 `IO.SignalMonitor`；同一进程运行多个 WebHost 时需要额外隔离。
- 自定义 server 必须提供 `server.IServerAddressesFeature`，否则宿主会明确失败。
- 缺少请求耗时、状态码、连接数、拒绝原因等结构化运行指标。
- `ShutdownTimeout` 不能强制中断不响应取消的自定义同步调用。

## 文档

- [API 参考](https://pkg.go.dev/github.com/go-netcore/ghost)
- [指南](https://doc.go-netcore.net/cn/ghost)
- [源码仓库](https://github.com/go-netcore/ghost)

## 许可证

本项目使用 [Apache License 2.0](LICENSE)。
