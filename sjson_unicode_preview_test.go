package sjson

import (
	"testing"
	"unicode/utf8"
)

func TestSjsonUnicodePreview(t *testing.T) {
	got := sjsonUnicodePreview("Go世界",3)
	if !utf8.ValidString(got) || got!="Go世" { t.Fatalf("value=%q valid=%v",got,utf8.ValidString(got)) }
}

func TestSjsonUnicodePreviewKeepsShortText(t *testing.T) {
	if got:=sjsonUnicodePreview("世界",5); got!="世界" { t.Fatalf("value=%q",got) }
}
