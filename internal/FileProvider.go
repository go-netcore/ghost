// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by the Apache License 2.0, which can
// be found in the LICENSE file.

package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-netcore/core"
	"github.com/go-netcore/core/IO"
)

type FileProvider struct {
	_path string
}

func (t *FileProvider) Ctor() {}

func (t *FileProvider) Ctor_(path string) {
	if path == "" {
		t._path = ""
		return
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		t._path = filepath.Clean(path)
		return
	}
	t._path = filepath.Clean(absolute)
}

func (t *FileProvider) Root() string {
	return t._path
}

func (t *FileProvider) GetFileInfo() (IO.IFileInfo, error) {
	return t.GetFileInfoByPath(".")
}

func (t *FileProvider) GetFileInfoByPath(path string) (IO.IFileInfo, error) {
	target, err := t.resolve(path)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(target)
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &fileInfo{_file: file, _info: info}, nil
}

func (t *FileProvider) resolve(path string) (string, error) {
	if t._path == "" {
		return "", fmt.Errorf("file provider root path is empty")
	}
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("file path must be relative: %q", path)
	}
	cleaned := filepath.Clean(path)
	if cleaned == "." {
		root, err := filepath.EvalSymlinks(t._path)
		if err != nil {
			return "", fmt.Errorf("resolve provider root %q: %w", t._path, err)
		}
		return root, nil
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes provider root: %q", path)
	}
	root, err := filepath.EvalSymlinks(t._path)
	if err != nil {
		return "", fmt.Errorf("resolve provider root %q: %w", t._path, err)
	}
	target := filepath.Join(root, cleaned)
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", fmt.Errorf("resolve file %q: %w", path, err)
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file path escapes provider root: %q", path)
	}
	return resolved, nil
}

func (t *FileProvider) Watch() core.IChangeToken {
	return noChangeToken{}
}

var _ IO.IFileProvider = (*FileProvider)(nil)

type noChangeToken struct{}

func (noChangeToken) HasChange() bool { return false }

func (noChangeToken) RegisterChangeCallback(func(states []any), ...any) {}

type fileInfo struct {
	_file *os.File
	_info os.FileInfo
}

func (t *fileInfo) File() *os.File {
	return t._file
}

func (t *fileInfo) FileInfo() os.FileInfo {
	return t._info
}
