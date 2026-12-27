// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/http"
)

type ApplicationBuilder = http.ApplicationBuilder

type DefaultHttpContextFactory struct{}

func (t *DefaultHttpContextFactory) Ctor() {}

func (t *DefaultHttpContextFactory) Create(f features.IFeatureCollection) http.IHttpContext {
	context := &http.DefaultHttpContext{}
	context.Ctor_(f)
	return context
}
