package main

import("testing";"bytes";"fmt";"math/rand")

func ma1062Data(d ncNumcoreDType,n,k int) []byte {
 w:=d.Width();r:=rand.New(rand.NewSource(int64(481756+k)));p:=make([]byte,w*n)
 sh,eb,_:=ncNumcore_fpeSplit(d)
 for i:=range n{
  b:=r.Uint32()
  if k!=0 {
   exp:=uint32(12+r.Intn(7))
   if eb==8{exp+=114}
   b=b&^(uint32(1<<eb-1)<<sh)|exp<<sh
  }
  ncNumcorePutLE(p,w,i,b)
 }
 return p
}
func TestMA1062ExactFPE(t *testing.T){
 check:=func(d ncNumcoreDType,p []byte){
  z,ok:=ncNumcoreFPEEncode(d,p);if !ok{t.Fatal("unsupported fpe")}
  for m:=range 4 {
   q,ok:=ma1062FPEEncode(d,p,m);if !ok||!bytes.Equal(q,z){t.Fatalf("packet dtype=%d mode=%d len=%d differs",d,m,len(p))}
   for _,v:=range []bool{false,true}{
    x,e:=ma1062FPEDecode(d,q,len(p)/d.Width(),v);if e!=nil||!bytes.Equal(x,p){t.Fatalf("decode dtype=%d mode=%d len=%d %v",d,m,len(p),e)}
   }
  }
 }
 for _,d:=range []ncNumcoreDType{ncNumcoreDF16,ncNumcoreDBF16,ncNumcoreDF32}{
  for _,n:=range []int{0,1,2,3,7,8,9,17,257,4096,65536}{for k:=range 2{check(d,ma1062Data(d,n,k))}}
 }
 _,x:=ma1062Real(t);check(ncNumcoreDF16,x)
}
var ma1062Sink []byte
func BenchmarkMA1062(b *testing.B){
 for _,d:=range []ncNumcoreDType{ncNumcoreDF16,ncNumcoreDBF16,ncNumcoreDF32}{
  for _,n:=range []int{4096,65536}{
   x:=ma1062Data(d,n,1)
   if d==ncNumcoreDF16 {_,x=ma1062Real(b);x=x[:n*2]}
   p,_:=ncNumcoreFPEEncode(d,x)
   for i,m:=range []int{-1,1,2,3,-1}{
    b.Run(fmt.Sprintf("%d/%d/encode/%d-mode%d",d,n,i,m),func(b *testing.B){
     b.ReportAllocs();b.SetBytes(int64(len(x)))
     for b.Loop(){if m<0{ma1062Sink,_=ncNumcoreFPEEncode(d,x)}else{ma1062Sink,_=ma1062FPEEncode(d,x,m)}}
    })
   }
   for i,m:=range []bool{false,true,false}{
    b.Run(fmt.Sprintf("%d/%d/decode/%d-fast%v",d,n,i,m),func(b *testing.B){
     b.ReportAllocs();b.SetBytes(int64(len(x)))
     for b.Loop(){if m{ma1062Sink,_=ma1062FPEDecode(d,p,n,true)}else{ma1062Sink,_=ncNumcoreFPEDecode(d,p,n)}}
    })
   }
  }
 }
}
