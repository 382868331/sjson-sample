package sjson

import (
	"testing"

)

func TestSjsonConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := sjsonConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}

func TestSjsonConcurrentAggregateHandlesEmptyInput(t *testing.T) {
	if got := sjsonConcurrentAggregate(nil); got != 0 { t.Fatalf("empty sum=%d",got) }
}
