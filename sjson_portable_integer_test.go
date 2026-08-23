package sjson

import (
	"testing"

)

func TestSjsonPortableInteger(t *testing.T) {
	got,err:=sjsonPortableInteger("4294967296")
	if err!=nil || got!=4294967296 { t.Fatalf("got=%d err=%v",got,err) }
}
