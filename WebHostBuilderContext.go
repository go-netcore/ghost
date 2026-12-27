// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import "github.com/go-netcore/abs/configuration"

type webHostBuilderContext struct {
	_environment   IWebHostEnvironment
	_configuration configuration.IConfiguration
	_debug         bool
}

func (t *webHostBuilderContext) HostingEnvironment() IWebHostEnvironment {
	return t._environment
}

func (t *webHostBuilderContext) Configuration() configuration.IConfiguration {
	return t._configuration
}

func (t *webHostBuilderContext) configurationFile() string {
	if t._environment != nil && t._environment.IsDevelopment() {
		return "app.dev.json"
	}
	return "app.json"
}

func (t *webHostBuilderContext) Debug() bool {
	return t._debug
}
