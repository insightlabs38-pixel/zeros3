package main

import (
 "bytes"
 "io"
 "testing"
)

func TestMA2105LazyPinWorkerExact(t *testing.T) {
 l:=newAuthLab(t)
 payload:=b5Text(4803,413<<10)
 l.put("pin",payload)
 _,e:=g1Pin(l.s,payload)
 if e!=nil {t.Fatal(e)}
 l.close()
 l.open()
 for j:=0;j<3;j++ {
   r:=l.s.openObjectReader(l.man("pin"),byteRange{101,4196})
   p,ok:=r.(*primedReader)
   if !ok {r.close();t.Fatal("not an authority reader")}
   a,ok:=p.rd.(*authObjReader)
   if !ok {r.close();t.Fatal("not a native reader")}
   if _,ok:=a.body.(*authPinBody);!ok || !a.ctx.prefetch {r.close();t.Fatal("pin prefetch unavailable")}
   if (a.ctx.pf!=nil)!=(j==0) {r.close();t.Fatal("worker allocation must agree with physical-cache state",j)}
   var data []byte
   for {
     b,e:=r.next()
     if e==io.EOF {break}
     if e!=nil {r.close();t.Fatal(e)}
     data=append(data,b...)
   }
   r.close()
   if !bytes.Equal(data,payload[101:4197]) {t.Fatal("exact range")}
   if j==0 {
     warm:=l.s.openObjectReader(l.man("pin"),byteRange{0,int64(len(payload))-1})
     var whole []byte
     for {
       b,e:=warm.next()
       if e==io.EOF {break}
       if e!=nil {warm.close();t.Fatal(e)}
       whole=append(whole,b...)
     }
     warm.close()
     if !bytes.Equal(whole,payload){t.Fatal("full pinned warmup")}
   }
 }
}
