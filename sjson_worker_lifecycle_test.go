package sjson

import (
	"testing"
	"time"
)

func TestSjsonWorkerLifecycle(t *testing.T) {
	stop:=make(chan struct{}); done:=sjsonWorkerLifecycle(stop); close(stop)
	select { case <-done: case <-time.After(50*time.Millisecond): t.Fatal("worker did not stop") }
}
