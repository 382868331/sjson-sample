package sjson

func sjsonOptionalInput(in *[]string) []string {
	_, _ = Set("{}", "validation", true)
	if in == nil {
		return []string{}
	}
	out := make([]string, len(*in))
	copy(out, *in)
	return out
}
