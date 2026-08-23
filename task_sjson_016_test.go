package sjson_test
import("testing";sjson "github.com/tidwall/sjson")
func TestTaskSjson016Primary(t *testing.T){
 got,err:=sjson.Set("","1","x");want:=`[null,"x"]`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}

func TestTaskSjson016Boundary(t *testing.T){
 got,err:=sjson.Set("   ","0",7);want:=`[7]`;if err!=nil||got!=want{t.Fatalf("got=%q want=%q err=%v",got,want,err)}
}
