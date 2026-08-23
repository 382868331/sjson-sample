package sjson

func sjsonOrderedBounds(a,b int) (min,max int) {
	if a>b { return a,b }
	return a,b
}
