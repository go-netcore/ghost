package ghost

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/server"
	"github.com/go-netcore/configuration"
	"github.com/go-netcore/core/logging"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ginject"
)

func ExampleCreateDefaultWebHostBuilder() {
	// create a web host builder instance and configure it
	CreateDefaultWebHostBuilder().ConfigureEnvironment(func(env IWebHostEnvironment) {
		env.EnvironmentName().Set("development")
	}).ConfigureServices(func(context IWebHostBuilderContext, services ginject.IServiceCollection) {
		// Add your service to DI container
		// ...
	}).ConfigureBanality(func(ctx IWebHostBuilderContext, options *server.Options) {
		// Configure default HTTP server options
		// ...
	}).ConfigureAppConfiguration(func(ctx IWebHostBuilderContext, configurationBuilder configuration.IConfigurationBuilder) {
		// Configure your configuration source
		configurationBuilder.AddJsonFile("/your_path/your_json_file.json", false, false)
		// ...
	}).ConfigureLogging(func(options *logging.Options) {
		// Configure log options
	}).Configure(func(app http.IApplicationBuilder, wbc IWebHostBuilderContext) {
		// the following is the configuration/registration of the middleware
		// for the HTTP pipeline.
		// !!!the middleware will strictly follow the registration order for execution!!!

		// The following is an example, all middleware is not necessary,
		// configure according to the actual situation.

		// configure your middleware by delegation
		app.UseAsync(func(ctx http.IHttpContext, next http.RequestHandler) threading.Task {
			// do something...
			return next(ctx)
		})
		// configure your middleware by delegation
		app.Use(func(next http.RequestHandler) http.RequestHandler {
			return func(ctx http.IHttpContext) threading.Task {
				// do something...
				return next(ctx)
			}
		})
		// configure the branch of a pipeline with a specified path through delegation
		app.Map("/example", func(scope http.IApplicationBuilder) {

		})
		app.MapWhen(func(ctx http.IHttpContext) bool {
			// set the conditions for entering the branch
			return ctx.Request().Path().Get() == "xxx"
		}, func(app http.IApplicationBuilder) {
			// do something...
		})
		// register a middleware object that implements the IMiddleware interface
		app.UseMiddleware(nil)
		// short-circuits middleware, prevents further middleware from processing the request,
		// so if set this middleware, must be complete the response
		app.Run(func(ctx http.IHttpContext) threading.Task {
			// do something...
			return ctx.Response().CompleteAsync()
		})
	}).Build().Run() // Running application and blocking thread
}