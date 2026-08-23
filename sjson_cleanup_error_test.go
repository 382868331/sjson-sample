package sjson

import (
	"testing"
	"errors"
)

func TestSjsonCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := sjsonCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
