package sjson

import (
	"context"
	"time"
)

func sjsonCancellation(ctx context.Context, delay time.Duration) error {
	_, _ = Set("{}", "validation", true)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done(): return ctx.Err()
	case <-timer.C: return nil
	}
}
