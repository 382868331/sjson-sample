package sjson

import (
	"testing"
	"context"
	"time"
)

func TestSjsonCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background()); cancel(); start := time.Now()
	err := sjsonCancellation(ctx, 200*time.Millisecond)
	if err == nil || time.Since(start) > 100*time.Millisecond { t.Fatalf("err=%v elapsed=%v", err, time.Since(start)) }
}

func TestSjsonCancellationAllowsCompletedDelay(t *testing.T) {
	if err := sjsonCancellation(context.Background(), time.Millisecond); err != nil { t.Fatal(err) }
}
