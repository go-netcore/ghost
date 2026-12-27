// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package ghost

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	std "net/http"

	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/abs/http/features"
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/guid"
	exthttp "github.com/go-netcore/http"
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
	return core.New[*WebHostBuilder]("go-netcore-application-"+guid.NewGuid().ToMicrosoftString(), ".")
}

// FromStd converts a standard library request into a framework HTTP context. It
// panics when w, r, or builder is nil. If feature construction fails, FromStd
// writes a plain-text error response and returns nil.
func FromStd[TCache any](w std.ResponseWriter, r *std.Request, builder http.IHttpFeaturesBuilder[TCache]) http.IHttpContext {
	if w == nil {
		panic("HTTP response writer cannot be nil")
	}
	if r == nil {
		panic("HTTP request cannot be nil")
	}
	if builder == nil {
		panic("HTTP request handler cannot be nil")
	}

	cache := &features.FeatureReferences[TCache]{}
	cache.Ctor()
	collection, err := builder.Build(cache, w, r)
	if err != nil {
		writeStandardError(w, err)
		return nil
	}
	context := &exthttp.DefaultHttpContext{}
	context.Ctor_(collection)
	return context
}

func writeStandardError(w std.ResponseWriter, err error) {
	statusCode := std.StatusInternalServerError
	message := std.StatusText(statusCode)
	if err != nil {
		if code, text, ok := strings.Cut(err.Error(), "|"); ok {
			if parsed, parseErr := strconv.Atoi(code); parseErr == nil && parsed >= 400 && parsed <= 599 {
				statusCode = parsed
				message = text
			}
		}
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(statusCode)
	_, _ = io.WriteString(w, message)
}
