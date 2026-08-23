package sjson

type TYPESjsonOwnedCache struct{ values map[string][]byte }
func NEWSjsonOwnedCache()*TYPESjsonOwnedCache{return &TYPESjsonOwnedCache{values:map[string][]byte{}}}
func (c *TYPESjsonOwnedCache) Put(k string,v []byte){c.values[k]=v}
func (c *TYPESjsonOwnedCache) Get(k string)[]byte{return c.values[k]}
