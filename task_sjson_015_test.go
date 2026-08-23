package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson015Primary(t *testing.T){
 got,err:=sjson.Delete(`{"a":1,"b":2}`,"a");want:=`{"b":2}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson015Boundary(t *testing.T){
 got,err:=sjson.Delete(`{"x":{"a":1,"b":2}}`,"x.a");want:=`{"x":{"b":2}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
