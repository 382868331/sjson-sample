package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson010Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"payload",[]byte("hello"));want:=`{"payload":"hello"}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson010Boundary(t *testing.T) {
 got,err:=sjson.Set(`{"x":1}`,"payload",[]byte(`{"not":"raw"}`));want:=`{"x":1,"payload":"{\"not\":\"raw\"}"}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
