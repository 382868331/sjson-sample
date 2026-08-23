package sjson

import (
	"testing"
	"math"
)

func TestSjsonCheckedProduct(t *testing.T) {
	if got,err := sjsonCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestSjsonCheckedProductMultipliesSafeValues(t *testing.T) {
	if got,err := sjsonCheckedProduct(12,11); err!=nil || got!=132 { t.Fatalf("got=%d err=%v",got,err) }
}
