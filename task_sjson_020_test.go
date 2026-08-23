package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson020Primary(t *testing.T){
 got,err:=sjson.Set(`{"friends":[{"last":"Murphy"},{"last":"Craig"}]}`,`friends.#(last="Murphy").last`,"Jones");want:=`{"friends":[{"last":"Jones"},{"last":"Craig"}]}`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
