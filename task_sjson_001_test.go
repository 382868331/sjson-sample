package sjson_test

import (
 "encoding/json"
 "testing"
 sjson "github.com/tidwall/sjson"
)

var _=json.Valid

func TestTaskSjson001Primary(t *testing.T) {
 got,err:=sjson.Set(`{"a":1}`,"",2);want:=`{"a":1}`;bad:=err==nil;if bad||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson001Boundary(t *testing.T) {
 got,err:=sjson.Delete(`{"a":1}`,"");want:=`{"a":1}`;bad:=err==nil;if bad||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
