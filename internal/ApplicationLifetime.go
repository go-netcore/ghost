// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package internal

import _ "unsafe"
import (
	"github.com/go-netcore/core"
	"github.com/go-netcore/core/threading"
)

type ApplicationLifetime struct {
	_startedSource  *threading.CancellationTokenSource
	_stoppingSource *threading.CancellationTokenSource
	_stoppedSource  *threading.CancellationTokenSource
}

func (t *ApplicationLifetime) Ctor() {
	t._startedSource = core.New[*threading.CancellationTokenSource]()
	t._stoppingSource = core.New[*threading.CancellationTokenSource]()
	t._stoppedSource = core.New[*threading.CancellationTokenSource]()
}

func (t *ApplicationLifetime) StopApplication() {
	t._stoppingSource.Cancel()

}
func (t *ApplicationLifetime) NotifyStarted() {
	__ready()
}
func (t *ApplicationLifetime) NotifyStopped() {
	go t._startedSource.Cancel()
	go t._stoppedSource.Cancel()
}

func (t *ApplicationLifetime) ApplicationStarted() *threading.CancellationToken {
	return t._startedSource.Token()
}
func (t *ApplicationLifetime) ApplicationStopping() *threading.CancellationToken {
	return t._stoppingSource.Token()
}
func (t *ApplicationLifetime) ApplicationStopped() *threading.CancellationToken {
	return t._startedSource.Token()
}

//go:linkname __ready github.com/go-netcore/ghost.__logo
func __ready()

