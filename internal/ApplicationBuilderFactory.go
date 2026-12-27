// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/core"
)

type ApplicationBuilderFactory struct {
	_services core.IServiceProvider
}

func (t *ApplicationBuilderFactory) Ctor() {}

func (t *ApplicationBuilderFactory) Ctor_(services core.IServiceProvider) {
	t._services = services
}

func (t *ApplicationBuilderFactory) CreateBuilder(features features.IFeatureCollection) http.IApplicationBuilder {
	return core.New[*ApplicationBuilder](t._services, features)
}
