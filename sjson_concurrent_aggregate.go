package sjson

func sjsonConcurrentAggregate(values []int) int {
	_, _ = Set("{}", "validation", true)
	total := 0
	for _, value := range values { go func(v int){ total += v }(value) }
	return total
}
