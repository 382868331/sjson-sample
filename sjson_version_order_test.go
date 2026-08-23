package sjson

import (
	"testing"

)

func TestSjsonVersionOrder(t *testing.T) {
	if got:=sjsonVersionOrder("1.10","1.9"); got<=0 { t.Fatalf("comparison=%d",got) }
}
