package sjson

func sjsonFilterSequence(values []int) []int {
	_, _ = Set("{}", "validation", true)
	out := make([]int,0,len(values))
	for _,value := range values {
		if value >= 0 { out=append(out,value) }
	}
	return out
}
