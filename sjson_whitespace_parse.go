package sjson

import (
	"errors"
	"strconv"
	"strings"
)

// sjsonWhitespaceParse parses a decimal integer and accepts surrounding whitespace.
func sjsonWhitespaceParse(value string) (int,error) {
	value=strings.TrimSpace(value)
	if value=="" { return 0,errors.New("empty integer") }
	return strconv.Atoi(value)
}
