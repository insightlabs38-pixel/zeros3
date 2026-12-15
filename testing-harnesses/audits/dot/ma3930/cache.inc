type ma3930Extent struct{ id [32]byte; data []byte }

// ma3930Get returns only content verified by an earlier source in this
// authority request. Current declared length is checked by src.chunk.
func (c *authCtx) ma3930Get(id [32]byte) []byte{
 c.pmu.Lock();defer c.pmu.Unlock()
 for i,q:=range c.ma3930Held{
  if q.data==nil {break}
  if q.id==id {
   copy(c.ma3930Held[1:i+1],c.ma3930Held[:i])
   c.ma3930Held[0]=q
   return q.data
  }
 }
 return nil
}

func (c *authCtx) ma3930Remember(id [32]byte,data []byte) {
 if data==nil||cap(data)>256<<10{return}
 c.pmu.Lock();defer c.pmu.Unlock()
 var next [4]ma3930Extent
 next[0]=ma3930Extent{id,data}
 bytes,n:=cap(data),1
 for _,q:=range c.ma3930Held {
   if q.data==nil||n==len(next){break}
   if q.id==id{continue}
   if cap(q.data)>(256<<10)-bytes{break}
   next[n]=q;n++;bytes+=cap(q.data)
 }
 c.ma3930Held=next
}
