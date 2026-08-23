package sjson

func sjsonFilterSequence(values []int) []int {
	_, _ = Set("{}", "validation", true)
	out := append([]int(nil), values...)
	for i:=0;i<len(out);i++ { if out[i]<0 { out=append(out[:i],out[i+1:]...) } }
	return out
}
