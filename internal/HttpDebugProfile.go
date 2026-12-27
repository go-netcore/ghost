// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	std "net/http"
	"net/http/pprof"
)
import (
	"github.com/go-netcore/abs/http"
	"github.com/go-netcore/core/threading"
)

// UseDebugProfile registers the standard library pprof endpoints on app.
func UseDebugProfile(app http.IApplicationBuilder) {
	if app == nil {
		panic("application builder cannot be nil")
	}
	app.Map("/debug/pprof", func(scope http.IApplicationBuilder) {
		scope.Map("/cmdline", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				r, w := context.ToStd()
				return serveWithStd(r, w, context, pprof.Cmdline)
			})
		})
		scope.Map("/profile", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				r, w := context.ToStd()
				return serveWithStd(r, w, context, pprof.Profile)
			})
		})
		scope.Map("/symbol", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				r, w := context.ToStd()
				return serveWithStd(r, w, context, pprof.Symbol)
			})
		})
		scope.Map("/trace", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				r, w := context.ToStd()
				return serveWithStd(r, w, context, pprof.Trace)
			})
		})
		scope.Map("/", func(app http.IApplicationBuilder) {
			app.Run(func(context http.IHttpContext) threading.Task {
				r, w := context.ToStd()
				return serveWithStd(r, w, context, pprof.Index)
			})
		})
	})
}

func serveWithStd(r *std.Request, w http.IHttpStandardResponse, context http.IHttpContext, handler std.HandlerFunc) threading.Task {
	handler.ServeHTTP(w, r)
	if w.Loaded() {
		return threading.CompletedTask()
	}
	w.CommitHeaders()
	return context.Response().CompleteAsync()
}
