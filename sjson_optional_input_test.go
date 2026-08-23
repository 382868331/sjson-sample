package sjson

import (
	"testing"

)

func TestSjsonOptionalInput(t *testing.T) {
	got := sjsonOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}
