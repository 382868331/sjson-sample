package sjson_test

import (
 "testing"
 sjson "github.com/tidwall/sjson"
)

func TestTaskSjson006Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"enabled",true);want:=`{"enabled":true}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson006Boundary(t *testing.T) {
 got,err:=sjson.Set(`{"nested":{}}`,"nested.ready",true);want:=`{"nested":{"ready":true}}`;if err!=nil||string(got)!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
