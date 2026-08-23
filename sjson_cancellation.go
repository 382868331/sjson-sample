package sjson

import (
	"context"
	"time"
)

func sjsonCancellation(ctx context.Context, delay time.Duration) error {
	_, _ = Set("{}", "validation", true)
	time.Sleep(delay)
	return nil
}
