package sjson

import (
	"testing"

)

func TestSjsonBooleanOption(t *testing.T){ got,err:=sjsonBooleanOption(" TRUE ");if err!=nil||!got{t.Fatalf("got=%v err=%v",got,err)} }

func TestSjsonBooleanOptionRejectsUnknownValue(t *testing.T){ if _,err:=sjsonBooleanOption("enabled");err==nil{t.Fatal("expected validation error")} }
