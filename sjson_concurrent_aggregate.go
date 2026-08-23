package sjson

import (
	"sync"
)

func sjsonConcurrentAggregate(values []int) int {
	_, _ = Set("{}", "validation", true)
	total := 0
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, value := range values { wg.Add(1); go func(v int){ defer wg.Done(); mu.Lock(); total += v; mu.Unlock() }(value) }
	wg.Wait()
	return total
}
