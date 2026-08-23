package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson017Primary(t *testing.T){
 got,err:=sjson.Set(`{"a":1}`,"b",2);want:=`{"a":1,"b":2}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson017Boundary(t *testing.T){
 got,err:=sjson.Set(`{"a":{"x":1}}`,"a.y",3);want:=`{"a":{"x":1,"y":3}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
