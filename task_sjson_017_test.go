package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson017Primary(t *testing.T){
 got,err:=sjson.Set(`{"a":1}`,"b",2);want:=`{"a":1,"b":2}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
