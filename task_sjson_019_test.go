package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson019Primary(t *testing.T){
 got,err:=sjson.Set(`[1,2]`,"-1",3);want:=`[1,2,3]`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
