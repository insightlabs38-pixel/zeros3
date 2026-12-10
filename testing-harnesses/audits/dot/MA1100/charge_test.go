package main
import ("reflect"; "slices")
// Count backing regions once, even when many parsed page headers are slices
// inside the same raw recipe. Sizes are reachable capacity, not allocator RSS.
type ma1100Span struct{lo,hi uintptr}
type ma1100ChargeMap struct{ spans []ma1100Span; walked map[uintptr]bool; stringBytes int64 }
func (c *ma1100ChargeMap) span(lo,n uintptr) {
 if lo!=0&&n>0 {c.spans=append(c.spans,ma1100Span{lo,lo+n})}
}
func (c *ma1100ChargeMap) trace(v reflect.Value) {
 switch v.Kind(){
 case reflect.Pointer:
  if v.IsNil(){return}
  p:=v.Pointer()
  c.span(p,v.Elem().Type().Size())
  if !c.walked[p]{c.walked[p]=true;c.trace(v.Elem())}
 case reflect.Slice:
  if v.Cap()==0{return}
  sub:=v.Type().Elem()
  c.span(v.Pointer(),uintptr(v.Cap())*sub.Size())
  switch sub.Kind(){
  case reflect.Pointer,reflect.Struct,reflect.Slice,reflect.String:
   for i:=0;i<v.Len();i++{c.trace(v.Index(i))}
  }
 case reflect.Struct:
  for i:=0;i<v.NumField();i++{c.trace(v.Field(i))}
 case reflect.String:
  c.stringBytes+=int64(v.Len())
 }
}
func ma1100Charge(r *repPQRecipe,raw []byte) int64 {
 c:=ma1100ChargeMap{walked:map[uintptr]bool{}}
 c.trace(reflect.ValueOf(r))
 // Treat the entire original joined raw allocation as retained if any typed
 // slice points inside it, even if a prefix isn't visible in that typed slice.
 if cap(raw)>0{
  lo:=reflect.ValueOf(raw).Pointer()
  hi:=lo+uintptr(cap(raw))
  for _,q:=range c.spans{
   if q.lo>=lo&&q.lo<hi{c.span(lo,uintptr(cap(raw)));break}
  }
 }
 slices.SortFunc(c.spans,func(a,b ma1100Span)int{
  if a.lo<b.lo{return -1};if a.lo>b.lo{return 1};return 0
 })
 var end uintptr
 n:=c.stringBytes
 for _,r:=range c.spans{
  if r.hi<=end{continue}
  n+=int64(r.hi-max(r.lo,end))
  end=r.hi
 }
 return n
}


var ma1100TypeSizes = struct{recipe,col,seg,page,node,member int64}{
    int64(reflect.TypeOf(repPQRecipe{}).Size()),
    int64(reflect.TypeOf(repPQColRec{}).Size()),
    int64(reflect.TypeOf(repPQSeg{}).Size()),
    int64(reflect.TypeOf(repPQPage{}).Size()),
    int64(reflect.TypeOf(repPQnodeRef{}).Size()),
    int64(reflect.TypeOf(repPQnodeMember{}).Size()),
 }
 func ma1100StaticCharge(r *repPQRecipe,raw []byte)int64{
    s:=ma1100TypeSizes
    // Header, inline frame and delta slices are views into raw. Their
    // backing capacity is already accounted for once.
    n:=int64(cap(raw))+s.recipe+int64(cap(r.Cols))*s.col+int64(cap(r.Segs))*s.seg+int64(cap(r.Digests))*32
    for i:=range r.Cols{ c:=&r.Cols[i]
       n+=int64(cap(c.Vm)+cap(c.Lm))*s.member
       n+=int64(cap(c.V.nodes)+cap(c.L.nodes))*s.node
    }
    for i:=range r.Segs{ p:=&r.Segs[i]
       if p.Page!=nil{n+=s.page}
       n+=int64(cap(p.Lay.LvlHdrs)+cap(p.Lay.ValHdrs))*8
       n+=int64(cap(p.Lay.LvlPad)+cap(p.Lay.ValPad))*4
    }
    n+=int64(cap(r.ma1100Slim))*int64(reflect.TypeOf(ma1100Seg{}).Size())
    for i:=range r.ma1100Slim {
      p:=&r.ma1100Slim[i]
      if p.page!=nil{n+=s.page}
      if l:=p.layout;l!=nil{
       n+=int64(reflect.TypeOf(repPQlayout{}).Size())
       n+=int64(cap(l.LvlHdrs)+cap(l.ValHdrs))*8
       n+=int64(cap(l.LvlPad)+cap(l.ValPad))*4
      }
    }
    return n
 }
