// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import "github.com/go-netcore/abs/configuration"

// IWebHostBuilderContext carries the hosting environment and configuration of a
// Web host.
type IWebHostBuilderContext interface {
	HostingEnvironment() IWebHostEnvironment
	Configuration() configuration.IConfiguration
	Debug() bool
}
