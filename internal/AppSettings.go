// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "github.com/go-netcore/core/logging"

type AppSettings struct {
	Logging				LoggingOptions
	Server				ServerOptions
	ConnectionString	string
}

func (t *AppSettings) Ctor() {
	t.Logging.LogLevel = logging.INFORMATION
}

type LoggingOptions struct {
	LogLevel			logging.LogLevel
}

type ServerOptions struct {
	Hosts       		[]HttpOptions
	Certificate			CertificateOptions
}

type HttpOptions struct {
	Scheme				string
	Address				string
	Port				int16
}

type CertificateOptions struct {
	Cert				string
	Key					string
}
