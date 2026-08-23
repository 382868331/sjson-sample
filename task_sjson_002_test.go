package sjson_test

import (
 "encoding/json"
 "testing"
 sjson "github.com/tidwall/sjson"
)

var _=json.Valid

func TestTaskSjson002Primary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"text",`a"b`);var obj map[string]interface{};parseErr:=json.Unmarshal([]byte(got),&obj);want:=`a"b`;actual,_:=obj["text"].(string);if err!=nil||parseErr!=nil||actual!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson002Boundary(t *testing.T) {
 got,err:=sjson.Set(`{}`,"text","a\nb");var obj map[string]interface{};parseErr:=json.Unmarshal([]byte(got),&obj);want:="a\nb";actual,_:=obj["text"].(string);if err!=nil||parseErr!=nil||actual!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
