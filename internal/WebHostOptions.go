// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "time"

type WebHostOptions struct {
	ApplicationName        string
	Environment            string
	StartupPackage         string
	WebRootPath            string
	ContentRootPath        string
	ShutdownTimeout        time.Duration
	PreventHostingStartup  bool
	SuppressStatusMessages bool
	DetailedErrors         bool
	CaptureStartupErrors   bool
	UseDebugProfile        bool
}

func (t *WebHostOptions) Ctor() {
	t.ShutdownTimeout = 5 * time.Second
}
