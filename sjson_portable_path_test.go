package sjson

import (
	"testing"

)

func TestSjsonPortablePath(t *testing.T) {
	if got:=sjsonPortablePath("api/v1","items"); got!="api/v1/items" { t.Fatalf("path=%q",got) }
}
