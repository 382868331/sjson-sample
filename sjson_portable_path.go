package sjson

import (
	"path"
)

func sjsonPortablePath(base,name string) string {
	if base=="" { return path.Clean("/"+name) }
	return path.Join(base,name)
}
