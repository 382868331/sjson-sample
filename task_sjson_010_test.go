package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson010Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"payload",[]byte("hello"));want:=`{"payload":"hello"}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
