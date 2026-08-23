package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson008Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"ratio",float32(1.234567));want:=`{"ratio":1.2345670461654663}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
