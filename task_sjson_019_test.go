package sjson_test

import (
	sjson "github.com/tidwall/sjson"
	"testing"
)

func TestTaskSjson019Primary(t *testing.T) {
	got, err := sjson.Set(`[1,2]`, "-1", 3)
	want := `[1,2,3]`
	if err != nil || got != want {
		t.Fatalf("got=%q want=%q err=%v", got, want, err)
	}
}

func TestTaskSjson019Boundary(t *testing.T) {
	got, err := sjson.Set(`{"a":["x"]}`, "a.-1", "y")
	want := `{"a":["x","y"]}`
	if err != nil || got != want {
		t.Fatalf("got=%q want=%q err=%v", got, want, err)
	}
}
