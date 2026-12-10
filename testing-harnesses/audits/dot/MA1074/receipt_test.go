package main

import ("testing";"bytes";"math/rand";"fmt";"reflect")

func ma1074Inputs(k int) []byte {
 b:=make([]byte,768<<10);r:=rand.New(rand.NewSource(10841+int64(k)))
 switch k {
 case 0:r.Read(b)
 case 1:for i:=range b {b[i]=byte(i%23)}
 case 2:for i:=0;i<len(b);i+=4096 {if i%12288==0{r.Read(b[i:i+4096])}else{copy(b[i:],bytes.Repeat([]byte("checkpoint archive"),116))}}
 }
 return b
}
func TestMA1074Exact(t *testing.T){
 for n:=0;n<=4<<20;n+=3131{
  a:=hcLz4z3_appendExt(nil,n);b:=ma1074AppendExt(nil,n)
  if !bytes.Equal(a,b){t.Fatal("write differs")}
  x,y,e:=ma1074ExtLen(b);if e!=nil||x!=n||y!=len(b){t.Fatal("read differs",x,y,e)}
 }
 for _,n:=range []int{0,1,253,254,255,256,510,511,2040,2041}{
  b:=ma1074AppendExt(nil,n);a,k,e:=ma1074ExtLen(b)
  if e!=nil||a!=n||k!=len(b){t.Fatal("stride edge differs",n)}
 }
 for k:=range 3{
  a:=ma1074Inputs(k)
  for _,size:=range []int{512,4096,65536,len(a)} {
   b:=a[:size]
   z,ok:=hcLz4z3PredictBlock(hcLz4z3PredDefault,b,1);if !ok{t.Fatal("producer refuses")}
   w,seqs,e:=hcLz4z3Decode(z,len(b),hcLz4z3Limits{MaxDecoded:len(b)})
   if e!=nil||!bytes.Equal(w,b){t.Fatal("incumbent mismatch",e)}
   for m:=range 4 {
    out,e:=ma1074BuildH(nil,b,seqs,m)
    if e!=nil||!bytes.Equal(out,z){t.Fatalf("replay k=%d size=%d mode=%d %v",k,size,m,e)}
    got,x,e:=ma1074DecodeH(out,nil,len(b),hcLz4z3Limits{MaxDecoded:len(b)})
    if e!=nil||!bytes.Equal(got,b)||!reflect.DeepEqual(seqs,x){t.Fatal("decode or sequence layout mismatch",e)}
   }
  }
 }
}
var ma1074Sink []byte
var ma1074Seq []hcLz4z3Seq
func BenchmarkMA1074(b *testing.B){
 for _,k:=range []int{0,1,2}{
  x:=ma1074Inputs(k);z,ok:=hcLz4z3PredictBlock(hcLz4z3PredDefault,x,1);if !ok{b.Fatal("producer refuses")}
  lim:=hcLz4z3Limits{MaxDecoded:len(x)}
  _,seq,e:=hcLz4z3Decode(z,len(x),lim);if e!=nil{b.Fatal(e)}
  for i,m:=range []int{0,1,2,3,0}{
   b.Run(fmt.Sprintf("%d/build/%d-m%d",k,i,m),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(x)))
    for b.Loop(){if m==0{ma1074Sink,e=hcLz4z3BuildH(nil,x,seq)}else{ma1074Sink,e=ma1074BuildH(nil,x,seq,m)};if e!=nil{b.Fatal(e)}}
   })
  }
  for i,m:=range []bool{false,true,false}{
   b.Run(fmt.Sprintf("%d/decode/%d-fast%v",k,i,m),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(x)))
    for b.Loop(){
     if m{ma1074Sink,ma1074Seq,e=ma1074DecodeH(z,nil,len(x),lim)}else{ma1074Sink,ma1074Seq,e=hcLz4z3Decode(z,len(x),lim)}
     if e!=nil{b.Fatal(e)}
    }
   })
  }
 }
}
