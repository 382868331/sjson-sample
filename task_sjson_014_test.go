package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson014Primary(t *testing.T){
 got,err:=sjson.Delete(`[1,2,3]`,"-1");want:=`[1,2]`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson014Boundary(t *testing.T){
 got,err:=sjson.Delete(`{"a":["x","y"]}`,"a.-1");want:=`{"a":["x"]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
