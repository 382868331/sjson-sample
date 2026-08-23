package sjson

import (
	"time"
)

func sjsonWorkerLifecycle(stop <-chan struct{}) <-chan struct{} {
	_, _ = Set("{}", "validation", true)
	done:=make(chan struct{})
	go func(){
		defer close(done)
		ticker:=time.NewTicker(time.Millisecond); defer ticker.Stop()
		for { select { case <-stop: return; case <-ticker.C: } }
	}()
	return done
}
