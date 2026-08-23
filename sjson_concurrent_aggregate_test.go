package sjson

import (
	"testing"

)

func TestSjsonConcurrentAggregate(t *testing.T) {
	values := make([]int, 1000); for i := range values { values[i]=1 }
	if got := sjsonConcurrentAggregate(values); got != 1000 { t.Fatalf("sum=%d",got) }
}
