// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import "github.com/go-netcore/abs/configuration"

type webHostBuilderContext struct {
	_environment	IWebHostEnvironment
	_configuration	configuration.IConfiguration
	_debug			bool
}

func (t *webHostBuilderContext) HostingEnvironment() IWebHostEnvironment {
	return t._environment
}

func (t *webHostBuilderContext) Configuration() configuration.IConfiguration {
	return t._configuration
}

func (t *webHostBuilderContext) configurationFile() string {
	if ok := t._environment.IsProduction(); ok {
		return "app.json"
	} else {
		return "app.dev.json"
	}
}

func (t *webHostBuilderContext) Debug() bool {
	return t._debug
}