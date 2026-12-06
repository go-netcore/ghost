package internal

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/go-netcore/core"
)

func TestWebHostEnvironmentDefaultsAndCaseInsensitiveComparison(t *testing.T) {
	environment := core.New[*WebHostEnvironment]()
	if !environment.IsDevelopment() || environment.IsProduction() {
		t.Fatal("default environment is not development")
	}
	environment.EnvironmentName().Set("Production")
	if !environment.IsProduction() || !environment.IsEnvironment(" production ") {
		t.Fatal("environment comparison is not case-insensitive")
	}
}

func TestWebHostEnvironmentPathSettersPreserveAbsolutePaths(t *testing.T) {
	environment := core.New[*WebHostEnvironment]()
	root := filepath.Join(string(filepath.Separator), "srv", "application")
	environment.ContentRootPath().Set(root)
	environment.WebRootPath().Set(filepath.Join(root, "wwwroot"))
	if got := environment.ContentRootPath().Get(); got != filepath.Clean(root) {
		t.Fatalf("content root = %q, want %q", got, filepath.Clean(root))
	}
	if strings.HasPrefix(environment.WebRootPath().Get(), "/"+string(filepath.Separator)) {
		t.Fatalf("web root contains a duplicated separator: %q", environment.WebRootPath().Get())
	}
}

func TestWebHostEnvironmentConcurrentAccess(t *testing.T) {
	environment := core.New[*WebHostEnvironment]()
	var waiters sync.WaitGroup
	for worker := 0; worker < 16; worker++ {
		waiters.Add(1)
		go func(worker int) {
			defer waiters.Done()
			for index := 0; index < 100; index++ {
				environment.ApplicationName().Get()
				environment.EnvironmentName().Set("production")
				environment.IsProduction()
				environment.WebRootPath().Set(filepath.Join("root", "wwwroot"))
				environment.ContentRootPath().Set(filepath.Join("root", "content"))
			}
		}(worker)
	}
	waiters.Wait()
}
