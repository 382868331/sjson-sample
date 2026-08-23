package sjson

import (
	"testing"
	"time"
)

func TestSjsonWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=sjsonWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}

func TestSjsonWorkerLifecycleStopsOnlyAfterSignal(t *testing.T) {
	stop:=make(chan struct{}); done:=sjsonWorkerLifecycle(stop)
	select { case <-done: t.Fatal("stopped early"); case <-time.After(2*time.Millisecond): }; close(stop); <-done
}
