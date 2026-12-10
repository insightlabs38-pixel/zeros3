package main
import ("reflect"; "slices")
// Count backing regions once, even when many parsed page headers are slices
// inside the same raw recipe. Sizes are reachable capacity, not allocator RSS.
type ma1096Span struct{lo,hi uintptr}
type ma1096ChargeMap struct{ spans []ma1096Span; walked map[uintptr]bool; stringBytes int64 }
func (c *ma1096ChargeMap) span(lo,n uintptr) {
 if lo!=0&&n>0 {c.spans=append(c.spans,ma1096Span{lo,lo+n})}
}
func (c *ma1096ChargeMap) trace(v reflect.Value) {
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
func ma1096Charge(r *repPQRecipe,raw []byte) int64 {
 c:=ma1096ChargeMap{walked:map[uintptr]bool{}}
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
 slices.SortFunc(c.spans,func(a,b ma1096Span)int{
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

