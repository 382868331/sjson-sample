package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson009Primary(t *testing.T) {
 got,err:=sjson.DeleteBytes([]byte(`{"a":1,"b":2}`),"a");want:=`{"b":2}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson009Boundary(t *testing.T) {
 got,err:=sjson.DeleteBytes([]byte(`{"a":{"x":1,"y":2}}`),"a.x");want:=`{"a":{"y":2}}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
