package sjson

import (
	"io"
)

func sjsonCompleteRead(r io.Reader,size int) ([]byte,error) {
	buf:=make([]byte,size)
	_,err:=r.Read(buf)
	return buf,err
}
