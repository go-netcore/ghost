// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import "os"
import "github.com/go-netcore/core/IO"

type FileProvider struct {
	_path		string
}

func (t *FileProvider) Ctor() {}

func (t *FileProvider) Ctor_(path string) { t._path = path }

func (t *FileProvider) GetFileInfo(path string) (IO.IFileInfo, error) {
	info, err := os.Stat(t._path + "/" + path)
	if err == nil {
		file, err := os.OpenFile(t._path + path, os.O_RDONLY, 0755)
		return &fileInfo{ _file: file, _info: info }, err
	}
	return nil, err
}
func (t *FileProvider) Watch(string) {
	panic("not implement")
}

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

