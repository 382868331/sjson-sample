package sjson

import "testing"

func TestTaskSjson004SparseArrayGap(t *testing.T) {
	got, err := Set(`[1]`, "3", 4)
	if err != nil || got != `[1,null,null,4]` {
		t.Fatalf("got=%s,err=%v", got, err)
	}
}
