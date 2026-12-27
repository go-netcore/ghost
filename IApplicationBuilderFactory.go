// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
)

type IApplicationBuilderFactory interface {
	CreateBuilder(features.IFeatureCollection) http.IApplicationBuilder
}
