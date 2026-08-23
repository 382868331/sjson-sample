package sjson

import (
	"testing"

)

func TestSjsonOptionalBuilder(t *testing.T) {
	if got:=sjsonOptionalBuilder(2); got!=3 { t.Fatalf("value=%d",got) }
}
