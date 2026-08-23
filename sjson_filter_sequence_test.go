package sjson

import (
	"testing"
	"reflect"
)

func TestSjsonFilterSequence(t *testing.T) {
	got:=sjsonFilterSequence([]int{1,-1,-2,3})
	if !reflect.DeepEqual(got,[]int{1,3}) { t.Fatalf("filtered=%v",got) }
}

func TestSjsonFilterSequenceDoesNotMutateInput(t *testing.T) {
	in:=[]int{1,-1,2}; _=sjsonFilterSequence(in)
	if !reflect.DeepEqual(in,[]int{1,-1,2}) { t.Fatalf("input=%v",in) }
}
