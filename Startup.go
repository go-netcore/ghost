// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/ginject"
)

type startup struct {
	//_configuration configuration.IConfiguration
	_configureApp core.EVENT_A2[http.IApplicationBuilder, IWebHostBuilderContext]
}

func (t *startup) Ctor() {}

func (t *startup) CtorConfigure(configureApp core.A2[http.IApplicationBuilder, IWebHostBuilderContext]) {
	t._configureApp = configureApp
}

func (t *startup) ConfigureServices(ginject.IServiceCollection, IWebHostBuilderContext) {}

func (t *startup) Configure(app http.IApplicationBuilder, ctx IWebHostBuilderContext) {
	if t._configureApp == nil {
		return
	}
	t._configureApp.Invoke(app, ctx)
}
