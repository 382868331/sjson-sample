package sjson

import (
	"testing"
	"math"
)

func TestSjsonCheckedProduct(t *testing.T) {
	if got,err := sjsonCheckedProduct(math.MaxInt64/2+1,2); err==nil || got!=0 { t.Fatalf("got=%d err=%v",got,err) }
}
