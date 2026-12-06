// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

/*
Package ghost provides the host environment for hosting Web applications.

The package is a central component of go-netcore, implemented host
environment to hosting the Web application based on system integration.
Its core features can be summarized into the following:

 1. Responsible for the startup and shutdown of applications, including initialization tasks such as reading configuration files and dependency registration.
 2. Support reading configuration from various sources such as environment variables and configuration files to achieve differentiated environment configuration.
 3. Implementing loose coupling design between components through dependency container management service registration.
 4. Building a middleware pipeline.
 5. Encapsulated the integration of the web server banality.Server, handling the reception and response of HTTP requests.
 6. Not mandatory to adopt all extensions of the project at once.
 7. The number of components/extensions increases or decreases according to demands, effectively controlling the complexity of the application.

# Requirement

The project root directory must have two files, app.json and app.dev.json,
as the default configuration files. The default file structure is:



# Built the Web host

The IWebHostBuilder interface is abstraction of web host builder defines
APIs for configuring and creating hosting.IHost instance. WebHostBuilder
is implementation of IWebHostBuilder.

Use the static method CreateDefaultWebHostBuilder to create a default
instance of the IWebHostBuilder interface and configure a Web host. For
example:

		import (
		    "github.com/go-netcore/ghost"
		    "github.com/go-netcore/ginject"
		    "github.com/go-netcore/http"
		    "github.com/go-netcore/swago"
		    ...
		)

		main() {
		    ghost.CreateDefaultWebHostBuilder().ConfigureEnvironment(func(environment ghost.IWebHostEnvironment) {
		        environment.EnvironmentName().Set("development")
		    }).ConfigureServices(func(context ghost.IWebHostBuilderContext, services ginject.IServiceCollection) {
		        swago.AddSwaggerGen(func(options *swago.SwaggerGenOptions) {
		            // configure doc information
		            options.SwaggerDoc(swago.ApiInfo{
		                Title:       "swagger test doc",
		                Version:     "test",
		                Description: "Testing Interface Document",
		            })

		            // configure authorization fields in HTTP headers
			        options.AddSecurityDefinition(swago.ApiSecurityScheme{
		                Type:        "apiKey",
		                Name:        "Authorization",
		                In:          swago.Header,
		                Description: "JWT authorization (data will be transmitted in the request header)",
		            })
		        }, services)
		    }).Configure(func(app http.IApplicationBuilder, ctx ghost.IWebHostBuilderContext) {
		        if ctx.HostingEnvironment().EnvironmentName().Get() == "development" {
		            swago.UseSwagger(app)
		            swago.UseSwaggerUI(func(options *swago.SwaggerUIOptions) {
		                options.SwaggerEndpoint("/swagger/v2/swagger.json", "open api")
		            }, app)
		        }
		    }).Build().Run()
		}

# Web-host

The WebHost is an implementation of hosting.IHost with web features, it's the core object
of web host for hosting web applications. It built by IWebHostBuilder.Build.

# Configure with the startup file

The IStartup is the abstraction of independent startup class, used to decouple the
IWebHostBuilder.ConfigureServices and IWebHostBuilder.Configure, optimizing the
encoding of the IWebHostBuilder when configuring host, making it more elegant.
Implement it and use the IWebHostBuilder.UseStartup to set up.

		// declare the startup struct
		type Startup struct {
		    _configuration configuration.IConfiguration
		}

		func (t *Startup) Ctor() {}
		// implements the property of IStartup interface
		func (t *Startup) Configuration() core.Property[configuration.IConfiguration] {
		    return core.PropertyFactory(func() configuration.IConfiguration {
		        return t._configuration
		    }, func(s configuration.IConfiguration) {
		        t._configuration = s
		    })
		}
		// for configure the DI contracts
		func (t *Startup) ConfigureServices(services ginject.IServiceCollection) {
		    //
		}
		// for configure pipeline
		func (t *Startup) Configure(app http.IApplicationBuilder, ctx ghost.IWebHostBuilderContext) {
		    //
		}

		// and in the main function, use the Startup struct like this
		main() {
		    ghost.CreateDefaultWebHostBuilder().ConfigureEnvironment(func(environment ghost.IWebHostEnvironment) {
		        environment.EnvironmentName().Set("development")
		    }).UseStartup(&Startup{}).Build().Run()
		}

# Application settings

The host use a JSON file as the

# Integrated extensions

The default components includes:
 github.com/go-netcore/abs               v1.0.0 # abstraction of configuration components
 github.com/go-netcore/banality          v0.1.0 # default HTTP server 'banality' for adapt IoC mode
 github.com/go-netcore/configuration     v1.0.0 # configuration for application
 github.com/go-netcore/core              v1.0.0 # IO specifications
 github.com/go-netcore/ginject           v1.0.0 # core component, implementation of DI
 github.com/go-netcore/hosting           v1.0.0 # local host service(no http)
 github.com/go-netcore/http              v1.0.0 # HTTP capability
 github.com/go-netcore/options           v1.0.0 # configure by dependency injection

# Available extensions

Other functional extensions:
 github.com/go-netcore/cache             v1.0.0 # implementation of memory cache
 github.com/go-netcore/cors              v1.0.0 # cross-origin resource sharing support
 github.com/go-netcore/hosting           v1.0.0 # local host service(no http)
 github.com/go-netcore/logging           v1.0.0 # generic log extension
 github.com/go-netcore/mvc               v1.0.0 # MVC support
 github.com/go-netcore/routing           v1.0.0 # HTTP routing endpoint
 github.com/go-netcore/security          v1.0.0 # authentication and authorization support
 github.com/go-netcore/session           v1.0.0 # HTTP session support
 github.com/go-netcore/static            v1.0.0 # static file support
 github.com/go-netcore/swago             v1.0.0 # famous swagger documentation support
 github.com/go-netcore/websockets        v1.0.0 # newly implemented websocket component

#  Customize Extensions

When customizing the implementation of extension components/services/middleware,
it is recommended to use static extension methods:

		// custom extension method for DI
		AddCustomService(service ginject.IServiceCollection) {
		    // do something....
		    // service.AddSingleton(...)
		    // or
		    // ginject.AddSingleton[ServiceType, ImplementationType](service)
		}

		// custom extension method for middleware
		UseCustomMiddleware(app http.IApplicationBuilder) {
		    // do something...
		    // app.UseAsync(...)
			// or
			// implemented middleware.IMiddleware interface and call app.UseMiddleware(...)
		}

# Transform to standard library

By the extension method ToStd, convert IHttpContext to standard library
HTTP object(net/http.ResponseWriter, r *net/http.Request) to support
certain requirements, for example:

		// simulate instance of HTTP context
		var ctx context.IHttpContext
		// convert to native object
		ToStd(ctx, func(w http.ResponseWriter, r *http.Request) {
		    // do something...
		})

# In the end

In theory, there can be an infinite number of services and middleware,
but they will consume corresponding memory resources. Balancing the
relationship between the two can make the application more robust.

(￣▽￣)～■cheers□～(￣▽￣)

# Core objects

IWebHostBuilder,
WebHostBuilder,
WebHost,
IStartup
*/
package ghost
//@ Create by 18lii 2023-1-13

import _ "unsafe"

func __flag()

//go:nosplit
//go:linkname __printf fmt.Printf
func __printf()

//go:nosplit
//go:linkname __logo
func __logo() {
	__flag()
}

//go:nosplit
//go:linkname __logf github.com/go-netcore/core/logging.__log_framework
func __logf(format string, args ...any)

const __log_format = "%c[1;40;32m%s - %s%c[0m"