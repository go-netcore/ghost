// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"fmt"
	"strings"
)
import "github.com/go-netcore/core/logging"

type AppSettings struct {
	Logging          LoggingOptions
	Server           ServerOptions
	ConnectionString string
}

func (t *AppSettings) Ctor() {
	t.Logging.LogLevel = logging.INFORMATION
}

func (t *AppSettings) Normalize() error {
	level := strings.ToUpper(strings.TrimSpace(string(t.Logging.LogLevel)))
	switch level {
	case "", "INFO", "INFORMATION":
		t.Logging.LogLevel = logging.INFORMATION
	case string(logging.DEBUG):
		t.Logging.LogLevel = logging.DEBUG
	case string(logging.WARNING):
		t.Logging.LogLevel = logging.WARNING
	case string(logging.ERROR):
		t.Logging.LogLevel = logging.ERROR
	default:
		return fmt.Errorf("invalid logging level %q", t.Logging.LogLevel)
	}

	for index := range t.Server.Hosts {
		host := &t.Server.Hosts[index]
		host.Scheme = strings.ToLower(strings.TrimSpace(host.Scheme))
		host.Address = strings.TrimSpace(host.Address)
		host.Address = strings.Trim(host.Address, "[]")
		if host.Scheme == "" {
			host.Scheme = "http"
		}
		if host.Scheme != "http" && host.Scheme != "https" {
			return fmt.Errorf("invalid server scheme %q", host.Scheme)
		}
		if host.Address == "" {
			host.Address = "localhost"
		}
		if host.Port == 0 {
			host.Port = 8080
		}
		if host.Port < 1 || host.Port > 65535 {
			return fmt.Errorf("invalid server port %d", host.Port)
		}
	}
	return nil
}

type LoggingOptions struct {
	LogLevel logging.LogLevel
}

type ServerOptions struct {
	Hosts       []HttpOptions
	Certificate CertificateOptions
}

type HttpOptions struct {
	Scheme  string
	Address string
	Port    int
}

type CertificateOptions struct {
	Cert string
	Key  string
}
