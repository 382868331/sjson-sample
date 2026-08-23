package sjson

import (
	"testing"
	"reflect"
)

func TestSjsonBatchParse(t *testing.T) {
	got, err := sjsonBatchParse([]string{"10","bad","30"})
	if err == nil || got != nil { t.Fatalf("got=%v err=%v", got, err) }
}

func TestSjsonBatchParseAcceptsCompleteInput(t *testing.T) {
	got, err := sjsonBatchParse([]string{"10","20"})
	if err != nil || !reflect.DeepEqual(got, []int{10,20}) { t.Fatalf("got=%v err=%v", got, err) }
}
