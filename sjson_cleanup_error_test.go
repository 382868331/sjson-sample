package sjson

import (
	"testing"
	"errors"
)

func TestSjsonCleanupError(t *testing.T) {
	want := errors.New("close failed")
	if err := sjsonCleanupError(func() error{return nil}, func() error{return want}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}

func TestSjsonCleanupErrorKeepsPrimaryError(t *testing.T) {
	want := errors.New("run failed")
	if err := sjsonCleanupError(func() error{return want}, func() error{return errors.New("close")}); !errors.Is(err,want) { t.Fatalf("err=%v",err) }
}
