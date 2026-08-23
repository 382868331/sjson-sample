package sjson

import (
	"testing"
	"reflect"
)

func TestSjsonBatchParse(t *testing.T) {
	got, err := sjsonBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}
