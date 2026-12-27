// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type WebHostEnvironment struct {
	_mu                      sync.RWMutex
	_envName                 string
	_appName                 string
	_webRoot                 string
	_contentRoot             string
	_contentRootFileProvider IO.IFileProvider
	_webRootFileProvider     IO.IFileProvider
}

func (t *WebHostEnvironment) Ctor() {
	t._envName = Development
	if root, err := os.Getwd(); err == nil {
		root = filepath.Clean(root)
		t._contentRoot = root
		t._webRoot = filepath.Join(root, "wwwroot")
		t._contentRootFileProvider = core.New[*FileProvider](root)
		t._webRootFileProvider = core.New[*FileProvider](t._webRoot)
	}
}

func (t *WebHostEnvironment) ContentRootFileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._contentRootFileProvider
	}, func(f IO.IFileProvider) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._contentRootFileProvider = f
	})
}

func (t *WebHostEnvironment) WebRootFileProvider() core.Property[IO.IFileProvider] {
	return core.PropertyFactory(func() IO.IFileProvider {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._webRootFileProvider
	}, func(f IO.IFileProvider) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._webRootFileProvider = f
	})
}

func (t *WebHostEnvironment) ApplicationName() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._appName
	}, func(s string) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._appName = s
	})
}
func (t *WebHostEnvironment) EnvironmentName() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._envName
	}, func(s string) {
		t._mu.Lock()
		defer t._mu.Unlock()
		t._envName = strings.TrimSpace(s)
	})
}
func (t *WebHostEnvironment) WebRootPath() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._webRoot
	}, func(s string) {
		t._mu.Lock()
		defer t._mu.Unlock()
		previous := t._webRoot
		t._webRoot = normalizeEnvironmentPath(s)
		if t._webRoot != "" && generatedFileProvider(t._webRootFileProvider, previous) {
			t._webRootFileProvider = core.New[*FileProvider](t._webRoot)
		}
	})
}
func (t *WebHostEnvironment) ContentRootPath() core.Property[string] {
	return core.PropertyFactory(func() string {
		t._mu.RLock()
		defer t._mu.RUnlock()
		return t._contentRoot
	}, func(s string) {
		t._mu.Lock()
		defer t._mu.Unlock()
		previous := t._contentRoot
		t._contentRoot = normalizeEnvironmentPath(s)
		if t._contentRoot != "" && generatedFileProvider(t._contentRootFileProvider, previous) {
			t._contentRootFileProvider = core.New[*FileProvider](t._contentRoot)
		}
	})
}

func (t *WebHostEnvironment) IsDevelopment() bool {
	return t.IsEnvironment(Development)
}

func (t *WebHostEnvironment) IsProduction() bool {
	return t.IsEnvironment(Production)
}

func (t *WebHostEnvironment) IsEnvironment(n string) bool {
	t._mu.RLock()
	defer t._mu.RUnlock()
	return strings.EqualFold(strings.TrimSpace(t._envName), strings.TrimSpace(n))
}

func normalizeEnvironmentPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

func generatedFileProvider(provider IO.IFileProvider, previousPath string) bool {
	if provider == nil {
		return true
	}
	fileProvider, ok := provider.(*FileProvider)
	return ok && fileProvider.Root() == normalizeEnvironmentPath(previousPath)
}
