package sjson

import (
	"testing"

)

func TestSjsonOptionalInput(t *testing.T) {
	got := sjsonOptionalInput(nil)
	if got == nil || len(got) != 0 { t.Fatalf("nil input returned %#v", got) }
}

func TestSjsonOptionalInputCopyIsIndependent(t *testing.T) {
	in := []string{"a", "b"}; got := sjsonOptionalInput(&in); got[0] = "changed"
	if in[0] != "a" { t.Fatalf("copy aliases input: %#v", in) }
}
