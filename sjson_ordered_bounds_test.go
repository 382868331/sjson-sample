package sjson

import (
	"testing"

)

func TestSjsonOrderedBounds(t *testing.T) {
	min,max:=sjsonOrderedBounds(9,2)
	if min!=2 || max!=9 { t.Fatalf("range=(%d,%d)",min,max) }
}
