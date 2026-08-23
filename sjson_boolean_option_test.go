package sjson

import (
	"testing"

)

func TestSjsonBooleanOption(t *testing.T){ got,err:=sjsonBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }
