package sjson_test

import (
 "encoding/json"
 "testing"
 sjson "github.com/tidwall/sjson"
)

var _=json.Valid

func TestTaskSjson005Primary(t *testing.T) {
 got,err:=sjson.SetRaw(`{}`,"obj",`{"x":1}`);want:=`{"obj":{"x":1}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson005Boundary(t *testing.T) {
 got,err:=sjson.SetRaw(`{}`,"arr",`[1,2]`);want:=`{"arr":[1,2]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
