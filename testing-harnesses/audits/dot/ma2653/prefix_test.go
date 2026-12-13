package main

import (
 "encoding/json"
 "fmt"
 "runtime"
 "testing"
 "time"
)

func ma2653Rendered(p ma48Packet)[]byte{
 b,e:=json.Marshal(p);if e!=nil{panic(e)};return b
}
func ma2653ByRendering(p ma48Packet,limit int)int{
 // All rows in the original envelope included, with one separator
 // after the preceding row, plus the closers from the empty envelope.
 nilCopy:=p
 nilCopy.Items=[]ma48Row{}
 used:=len(ma2653Rendered(nilCopy))
 n:=0
 for i,row:=range p.Items{
  b,e:=json.Marshal(row);if e!=nil{panic(e)}
  step:=len(b);if i>0{step++}
  if used+step>limit{break}
  n++;used+=step
 }
 return n
}
func TestMA2653ExactPrefixFromLocalControlJSON(t *testing.T){
 fixture:=ma48Refs(t,"cmake6")
 for _,shape:=range []string{"escaped","mixed","wide"}{
  p:=ma48Packet{Version:3}
  for i:=range 10{
   chunks:=fixture
   if shape=="escaped"{chunks=fixture[:1]}
   if shape=="mixed"&&i%3==0{chunks=fixture[:2]}
   p.Items=append(p.Items,ma48Row{Key:fmt.Sprintf("row/%d/%q/\u2028",i,`]}, "items":[`),
    Version:"named",Metadata:map[string]string{"str":`"items":[{]}\\\\`, "punct":"]}{"},Chunks:chunks})
  }
  control:=ma2653Rendered(p)
  for cut:=0;cut<=len(p.Items);cut++ {
   wantPrefix:=p
   wantPrefix.Items=p.Items[:cut]
   cap:=len(ma2653Rendered(wantPrefix))
   for _,limit:=range []int{cap,cap-1,cap+1}{
    want:=ma2653ByRendering(p,limit)
    if got:=ma2653FittingPrefix(control,limit);got!=want{t.Fatal("prefix disagreed",shape,cut,limit,want,got)}
   }
  }
 }
 p:=ma48Packet{Version:3}
 for i:=range 420{p.Items=append(p.Items,ma48Row{Key:fmt.Sprintf("replica/%03d",i),Version:"native",Metadata:map[string]string{"some":"metadata"},Chunks:fixture})}
 raw:=ma2653Rendered(p)
 limit:=16<<20
 expect:=ma2653ByRendering(p,limit)
 if expect<=0||expect>=len(p.Items){t.Fatal("wrong wide control",expect)}
 for rep:=range 6{for j:=range 3{
  arm:=(rep+j)%3
  var a,b runtime.MemStats
  runtime.ReadMemStats(&a);now:=time.Now()
  var k int
  if arm==2{k=ma2653FittingPrefix(raw,limit)}else{k=ma2653ByRendering(p,limit)}
  ns:=time.Since(now).Nanoseconds();runtime.ReadMemStats(&b)
  if k!=expect {t.Fatal("size hint was not exact",k,expect)}
  short:=p;short.Items=p.Items[:k]
  if len(ma2653Rendered(short))>limit{t.Fatal("candidate did not independently fit")}
  t.Logf("MA2653 rep=%d arm=%d input=%d limit=%d prefix=%d alloc=%d ns=%d",rep,arm,len(raw),limit,k,b.TotalAlloc-a.TotalAlloc,ns)
 }}
}
