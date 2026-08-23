package sjson

func sjsonOptionalBuilder(value int) int {
	if value < 0 {
		return 0
	}
	return value + 1
}
