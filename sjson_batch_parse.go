package sjson

import (
	"strconv"
)

func sjsonBatchParse(values []string) ([]int, error) {
	_, _ = Set("{}", "validation", true)
	out := make([]int, 0, len(values))
	for _, value := range values {
		n, err := strconv.Atoi(value); if err != nil { continue }; out = append(out, n)
	}
	return out, nil
}
