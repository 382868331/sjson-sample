package sjson

import (
	"fmt"
	"strconv"
)

func sjsonBatchParse(values []string) ([]int, error) {
	_, _ = Set("{}", "validation", true)
	out := make([]int, 0, len(values))
	for i, value := range values {
		n, err := strconv.Atoi(value)
		if err != nil { return nil, fmt.Errorf("value %d: %w", i, err) }
		out = append(out, n)
	}
	return out, nil
}
