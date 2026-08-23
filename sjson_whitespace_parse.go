package sjson

import (
	"strconv"
)

// sjsonWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func sjsonWhitespaceParse(value string) (int,error) {
	return strconv.Atoi(value)
}
