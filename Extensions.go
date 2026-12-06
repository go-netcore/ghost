// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package ghost

import (
	"os"
	"path/filepath"
)
import std "net/http"
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/guid"
	"github.com/go-netcore/core/threading"
	"github.com/go-netcore/ghost/internal"
)

// CreateDefaultWebHostBuilder create a default web host builder instance to configure web application.
func CreateDefaultWebHostBuilder() IWebHostBuilder {
	if root, err := os.Getwd(); err == nil {
		root = filepath.Clean(root)
		name := filepath.Base(root)
		if name == "." || name == string(filepath.Separator) || name == "" {
			name = "go-netcore-application-" + guid.NewGuid().ToMicrosoftString()
		}
		return core.New[*WebHostBuilder](name, root)
	}
	return core.New[*WebHostBuilder]("go-netcore-application-" + guid.NewGuid().ToMicrosoftString())
}

// ToStd uses the golang native http.HandlerFunc delegation to handle HTTP communication,
// and the native objects http.ResponseWriter and *http.Request obtained from this method
// only support basic functions,  especially after converting http.ResponseWriter to http.Hijacker
// and taking over net.Conn, without strict management of the status of the hijack. Please handle
// the data that needs to be read/written to the stream before/after hijack by yourself.
func ToStd(ctx http.IHttpContext, handler std.HandlerFunc) threading.Task {
	return internal.ToStd(ctx, handler)
}
