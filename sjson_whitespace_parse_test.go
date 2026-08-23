package sjson

import (
	"testing"

)

func TestSjsonWhitespaceParse(t *testing.T) {
	got,err:=sjsonWhitespaceParse(" 42 ")
	if err!=nil || got!=42 { t.Fatalf("got=%d err=%v",got,err) }
}

func TestSjsonWhitespaceParseRejectsWhitespaceOnly(t *testing.T) {
	if _,err:=sjsonWhitespaceParse(" \n\t"); err==nil { t.Fatal("expected empty error") }
}
