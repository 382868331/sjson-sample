package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson011Primary(t *testing.T){
 got,err:=sjson.SetOptions(`{"a":{"b":1}}`,"a.b",2,&sjson.Options{Optimistic:true});want:=`{"a":{"b":2}}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson011Boundary(t *testing.T){
 got,err:=sjson.SetOptions(`{"items":[1,2]}`,"items.1",9,&sjson.Options{Optimistic:true});want:=`{"items":[1,9]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
