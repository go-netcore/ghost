// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
	"github.com/go-netcore/hosting"
)

// IWebHostEnvironment describes the hosting environment of a Web host.
type IWebHostEnvironment interface {
	hosting.IHostEnvironment
	WebRootPath() core.Property[string]
	WebRootFileProvider() core.Property[IO.IFileProvider]
}
