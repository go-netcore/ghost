// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "strings"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type WebHostEnvironment struct {
	_envName                 string
	_appName                 string
	_webRoot                 string
	_contentRoot             string
	_contentRootFileProvider IO.IFileProvider
	_webRootFileProvider     IO.IFileProvider
}

func (t *WebHostEnvironment) Ctor() {
	t._envName = Development
}

func (t *WebHostEnvironment) ContentRootFileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider {
		return t._contentRootFileProvider
	}, func(f IO.IFileProvider) {
		t._contentRootFileProvider = f
	})
}

func (t *WebHostEnvironment) WebRootFileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider {
		return t._webRootFileProvider
	}, func(f IO.IFileProvider) {
		t._webRootFileProvider = f
	})
}

func (t *WebHostEnvironment) ApplicationName() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._appName
	}, func(s string) {
		t._appName = s
	})
}
func (t *WebHostEnvironment) EnvironmentName() core.Property[string] {
	return core.PropertyFactory(func() string { return t._envName }, func(s string) { t._envName = s })
}
func (t *WebHostEnvironment) WebRootPath() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._webRoot
	}, func(s string) {
		if !strings.HasPrefix(s, "/") {
			s = "/" + s
		}
		t._webRoot = s
	})
}
func (t *WebHostEnvironment) ContentRootPath() core.Property[string] {
	return core.PropertyFactory(func() string {
		return t._contentRoot
	}, func(s string) {
		if !strings.HasPrefix(s, "/") {
			s = "/" + s
		}
		t._contentRoot = s
	})
}

func (t *WebHostEnvironment) IsDevelopment() bool {
	return t.IsEnvironment(Development)
}

func (t *WebHostEnvironment) IsProduction() bool {
	return t.IsEnvironment(Production)
}

func (t *WebHostEnvironment) IsEnvironment(n string) bool {
	return t._envName == n
}
