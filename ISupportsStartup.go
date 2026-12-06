// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import "github.com/go-netcore/abs/http"

type ISupportsStartup interface {
	Configure(func(http.IApplicationBuilder)) IWebHostBuilder
	UseStartup(IStartup) IWebHostBuilder
}
