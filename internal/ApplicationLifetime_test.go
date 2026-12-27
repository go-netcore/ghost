package internal

import (
	"sync"
	"testing"

	"github.com/go-netcore/core"
)

func TestApplicationLifetimeTransitions(t *testing.T) {
	lifetime := core.New[*ApplicationLifetime]()
	if lifetime.ApplicationStarted().IsCancel() || lifetime.ApplicationStopping().IsCancel() || lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("new lifetime has a canceled token")
	}
	lifetime.NotifyStarted()
	if !lifetime.ApplicationStarted().IsCancel() {
		t.Fatal("started token was not canceled")
	}
	if lifetime.ApplicationStopping().IsCancel() || lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("start notification changed stopping or stopped tokens")
	}
	lifetime.StopApplication()
	if !lifetime.ApplicationStopping().IsCancel() {
		t.Fatal("stopping token was not canceled")
	}
	if lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("stopped token was canceled before NotifyStopped")
	}
	lifetime.NotifyStopped()
	if !lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("stopped token was not canceled")
	}
}

func TestApplicationLifetimeStopBeforeStartKeepsStartedUncanceled(t *testing.T) {
	lifetime := core.New[*ApplicationLifetime]()

	lifetime.StopApplication()
	lifetime.NotifyStopped()
	if lifetime.ApplicationStarted().IsCancel() {
		t.Fatal("stopping before startup canceled the started token")
	}
	if !lifetime.ApplicationStopping().IsCancel() || !lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("stopping notifications did not cancel stopping and stopped tokens")
	}

	lifetime.NotifyStarted()
	if !lifetime.ApplicationStarted().IsCancel() {
		t.Fatal("started token was not canceled after an explicit NotifyStarted")
	}
}

func TestApplicationLifetimeNotificationsAreIdempotentAndConcurrent(t *testing.T) {
	lifetime := core.New[*ApplicationLifetime]()
	var waiters sync.WaitGroup
	for index := 0; index < 32; index++ {
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			lifetime.StopApplication()
			lifetime.NotifyStarted()
			lifetime.NotifyStopped()
		}()
	}
	waiters.Wait()
	if !lifetime.ApplicationStarted().IsCancel() || !lifetime.ApplicationStopping().IsCancel() || !lifetime.ApplicationStopped().IsCancel() {
		t.Fatal("concurrent lifecycle notifications did not cancel all tokens")
	}
}
