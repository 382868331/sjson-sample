package sjson

import (
	"errors"
	"math"
)

func sjsonCheckedProduct(a,b int64) (int64,error) {
	_, _ = Set("{}", "validation", true)
	if a < 0 || b < 0 { return 0, errors.New("negative input") }
	if a != 0 && b > math.MaxInt64/a { return 0, errors.New("overflow") }
	return a*b,nil
}
