package ghost_test

import (
	"fmt"

	"github.com/go-netcore/ghost"
	"github.com/go-netcore/ghost/applicationKeys"
)

func ExampleCreateDefaultWebHostBuilder() {
	builder := ghost.CreateDefaultWebHostBuilder()
	builder.ConfigureEnvironment(func(environment ghost.IWebHostEnvironment) {
		environment.EnvironmentName().Set("development")
	})
	builder.UseUrls("http://127.0.0.1:8080")

	fmt.Println(builder.GetSetting(applicationKeys.ServerUrlsKey))
	// Output: http://127.0.0.1:8080
}
