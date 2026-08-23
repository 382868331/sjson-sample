package sjson

import (
	"time"
)

func sjsonWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_, _ = Set("{}", "validation", true)
	done:=make(chan struct{})
	go func(){ for { time.Sleep(time.Millisecond) } }()
	return done
}
