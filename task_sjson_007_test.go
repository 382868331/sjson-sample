package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson007Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"delta",int64(-31));want:=`{"delta":-31}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
