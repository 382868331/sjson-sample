package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson018Primary(t *testing.T){
 got,err:=sjson.Set(`{}`,":0","zero");want:=`{"0":"zero"}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson018Boundary(t *testing.T){
 got,err:=sjson.Set(`{"0":"old"}`,":0","new");want:=`{"0":"new"}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
