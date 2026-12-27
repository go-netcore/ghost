package internal

import (
	"testing"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/logging"
)

func TestAppSettingsNormalizeDefaultsAndWidePort(t *testing.T) {
	settings := core.New[AppSettings]()
	settings.Server.Hosts = []HttpOptions{{Port: 40000}}
	if err := settings.Normalize(); err != nil {
		t.Fatal(err)
	}
	if settings.Logging.LogLevel != logging.INFORMATION {
		t.Fatalf("log level = %q", settings.Logging.LogLevel)
	}
	host := settings.Server.Hosts[0]
	if host.Scheme != "http" || host.Address != "localhost" || host.Port != 40000 {
		t.Fatalf("normalized host = %+v", host)
	}
}

func TestAppSettingsNormalizeRejectsInvalidValues(t *testing.T) {
	tests := []AppSettings{
		{Logging: LoggingOptions{LogLevel: "verbose"}},
		{Server: ServerOptions{Hosts: []HttpOptions{{Scheme: "ftp", Port: 80}}}},
		{Server: ServerOptions{Hosts: []HttpOptions{{Scheme: "http", Port: 70000}}}},
	}
	for _, settings := range tests {
		if err := settings.Normalize(); err == nil {
			t.Fatalf("Normalize() accepted %+v", settings)
		}
	}
}
