package sjson

import (
	"testing"
	"bytes"
	"io"
)

type chunkSjsonCompleteRead struct{ data []byte }
func (r *chunkSjsonCompleteRead) Read(p []byte)(int,error){ if len(r.data)==0{return 0,io.EOF}; n:=1;if len(p)<n{n=len(p)};copy(p,r.data[:n]);r.data=r.data[n:];return n,nil }
func TestSjsonCompleteRead(t *testing.T){ got,err:=sjsonCompleteRead(&chunkSjsonCompleteRead{data:[]byte("abcd")},4);if err!=nil||string(got)!="abcd"{t.Fatalf("got=%q err=%v",got,err)} }

func TestSjsonCompleteReadReportsTruncatedInput(t *testing.T) {
	if _,err:=sjsonCompleteRead(bytes.NewBufferString("ab"),4); err==nil { t.Fatal("expected short read error") }
}
