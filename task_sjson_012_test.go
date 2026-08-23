package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson012Primary(t *testing.T){
 got,err:=sjson.Set(`{"app.token":"old"}`,`app\.token`,"new");want:=`{"app.token":"new"}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson012Boundary(t *testing.T){
 got,err:=sjson.Delete(`{"a.b":1,"keep":2}`,`a\.b`);want:=`{"keep":2}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
