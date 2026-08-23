package sjson

import (
	"testing"
	"reflect"
)

func TestSjsonStableUnique(t *testing.T){ want:=[]string{"b","a","c"};got:=sjsonStableUnique([]string{"b","a","b","c"});if !reflect.DeepEqual(got,want){t.Fatalf("order=%v",got)} }

func TestSjsonStableUniqueHandlesEmptyInput(t *testing.T){ if got:=sjsonStableUnique(nil);len(got)!=0{t.Fatalf("result=%v",got)} }
