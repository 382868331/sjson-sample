package sjson

type TYPESjsonOwnedCache struct{ values map[string][]byte }
func NEWSjsonOwnedCache()*TYPESjsonOwnedCache{return &TYPESjsonOwnedCache{values:map[string][]byte{}}}
func (c *TYPESjsonOwnedCache) Put(k string,v []byte){c.values[k]=append([]byte(nil),v...)}
func (c *TYPESjsonOwnedCache) Get(k string)[]byte{
	v,ok:=c.values[k];if !ok{return nil}
	return append([]byte(nil),v...)
}
