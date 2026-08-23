package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson013Primary(t *testing.T){
 got,err:=sjson.Set(`{"a":{"b":1}}`,"a.b",2);want:=`{"a":{"b":2}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson013Boundary(t *testing.T){
 got,err:=sjson.Set(`{"a":{"b":{"c":1}}}`,"a.b.c",9);want:=`{"a":{"b":{"c":9}}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
