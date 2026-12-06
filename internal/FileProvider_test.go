package internal

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-netcore/core"
)

func TestFileProviderReadsRootAndRelativeFiles(t *testing.T) {
	root := t.TempDir()
	expected := []byte("provider-content")
	if err := os.WriteFile(filepath.Join(root, "file.txt"), expected, 0o600); err != nil {
		t.Fatal(err)
	}
	provider := core.New[*FileProvider](root)
	info, err := provider.GetFileInfoByPath("file.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer info.File().Close()
	actual, err := io.ReadAll(info.File())
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(expected) {
		t.Fatalf("file content = %q, want %q", actual, expected)
	}
	rootInfo, err := provider.GetFileInfo()
	if err != nil {
		t.Fatal(err)
	}
	defer rootInfo.File().Close()
	if !rootInfo.FileInfo().IsDir() {
		t.Fatal("root file info is not a directory")
	}
}

func TestFileProviderRejectsEscapingPaths(t *testing.T) {
	provider := core.New[*FileProvider](t.TempDir())
	for _, path := range []string{"..", "../outside", string(filepath.Separator) + "absolute"} {
		if info, err := provider.GetFileInfoByPath(path); err == nil {
			if info != nil && info.File() != nil {
				_ = info.File().Close()
			}
			t.Fatalf("GetFileInfoByPath(%q) succeeded", path)
		}
	}
}

func TestFileProviderRejectsEscapingSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "secret.txt")
	if err := os.Symlink(secret, link); err != nil {
		t.Skipf("symlink is unavailable: %v", err)
	}

	provider := core.New[*FileProvider](root)
	info, err := provider.GetFileInfoByPath("secret.txt")
	if err == nil {
		if info != nil && info.File() != nil {
			_ = info.File().Close()
		}
		t.Fatal("FileProvider followed a symlink outside its root")
	}
}

func TestFileProviderWatchDoesNotPanic(t *testing.T) {
	provider := core.New[*FileProvider](t.TempDir())
	token := provider.Watch()
	if token == nil {
		t.Fatal("Watch() returned nil")
	}
	if token.HasChange() {
		t.Fatal("no-op change token reports a change")
	}
	token.RegisterChangeCallback(func([]any) {})
}
