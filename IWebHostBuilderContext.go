// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import "github.com/go-netcore/abs/configuration"

// IWebHostBuilderContext carried the environment variables and
// configuration of web host.
type IWebHostBuilderContext interface {
	HostingEnvironment() IWebHostEnvironment
	Configuration() configuration.IConfiguration
	Debug() bool
}
