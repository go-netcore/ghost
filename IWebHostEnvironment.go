// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
	"github.com/go-netcore/hosting"
)

// IWebHostEnvironment represents environment variables of web
// host.
type IWebHostEnvironment interface {
	hosting.IHostEnvironment
	WebRootPath() core.Property[string]
	WebRootFileProvider() core.Property[IO.IFileProvider]
}
