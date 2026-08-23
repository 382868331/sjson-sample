package sjson

import (
	"errors"
	"math"
)

func sjsonCheckedProduct(a,b int64) (int64,error) {
	_, _ = Set("{}", "validation", true)
	product := a*b
	if product > math.MaxInt64 { return 0, errors.New("overflow") }
	return product,nil
}
