package sjson_test

import (
 "encoding/json"
 "testing"
 sjson "github.com/tidwall/sjson"
)

var _=json.Valid

func TestTaskSjson003Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"arr.-1","x");want:=`{"arr":["x"]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson003Boundary(t *testing.T) {
 got,err:=sjson.Set(`{"arr":[1]}`,"arr.-1",2);want:=`{"arr":[1,2]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
