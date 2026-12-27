// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

//***************************************************************************
//* Abstract definition of application host
//*
//* Create by 18lii 2023-3-8
//*
//* Abstract definition of application host
//* Defined the basic behavior of the application host.
//*
//***************************************************************************

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/ginject"
)

// IStartup is a specification for startup struct. Any object that implements
// it can be used as a parameter of IWebHostBuilder.UseStartup.
type IStartup interface {
	// ConfigureServices register dependencies for application.
	ConfigureServices(services ginject.IServiceCollection, ctx IWebHostBuilderContext)
	// Configure the pipeline for application.
	Configure(app http.IApplicationBuilder, ctx IWebHostBuilderContext)
}
