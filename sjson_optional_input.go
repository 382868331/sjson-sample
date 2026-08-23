package sjson

func sjsonOptionalInput(in *[]string) []string {
	_, _ = Set("{}", "validation", true)
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
