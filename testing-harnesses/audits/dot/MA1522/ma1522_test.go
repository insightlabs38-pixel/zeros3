package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "math"
 "os"
 "path/filepath"
 "testing"
)

type ma1522Fixture struct{name string; body []byte; full bool}
func ma1522Inputs(t testing.TB)[]ma1522Fixture{
 root:=os.Getenv("MA1522_WORKSPACE")
 files:=[]struct{name,path string}{{"source","recovery-df7172/src/zeros3.go"},{"git","ma1510/corpus/git-2.51.3.tar.xz"},{"ffmpeg","ma1510/corpus/ffmpeg-7.1.6.tar.xz"}}
 var out []ma1522Fixture
 for _,f:=range files{
   in,e:=os.ReadFile(filepath.Join(root,f.path));mustOKTB(t,e)
   for _,n:=range []int{1<<nativeBlockLog,(1<<nativeBlockLog)-113}{
    out=append(out,ma1522Fixture{fmt.Sprintf("%s%d",f.name,n),in[31037:31037+n],n==1<<nativeBlockLog})
   }
 }
 return out
}
func ma1522OrdinaryEntropy(b []byte)bool{
 if len(b)<512{return true}
 var h [256]uint32;for _,v:=range b{h[v]++}
 n:=float64(len(b));var total float64
 for _,k:=range h{if k>0{total-=float64(k)*math.Log2(float64(k)/n)}}
 return total/n<7.9
}
func TestMA1522ExactGateAndStoredBytes(t *testing.T){
 c:=newBlockCompressor(true,16);c.native=true
 for _,f:=range ma1522Inputs(t){
  for k:=0;k<11;k++{
   // Keep a full or short block while rotating input phase, to move the
   // symbol populations through the exact threshold.
   b:=append(bytes.Clone(f.body[k:]),f.body[:k]...)
   if ma1522OrdinaryEntropy(b)!=lzrcWorthTrying(b){t.Fatal("gate changed",f.name,k)}
   sum:=sha256.Sum256(b)
   packed,codec:=c.encode(b)
   d,e:=decodePackPayloadD(codec,packed,uint32(len(b)),sum,nil,nil,true)
   if e!=nil||!bytes.Equal(d,b){t.Fatal("encoded record inexact",f.name,k,e)}
   t.Logf("MA1522 exact shape=%s phase=%d use=%t codec=%d bytes=%d sha=%x",f.name,k,lzrcWorthTrying(b),codec,len(packed),sha256.Sum256(packed))
  }
 }
}
var ma1522Decision bool
var ma1522Size int
func BenchmarkMA1522GateAndChosenCodec(b *testing.B){
 for _,f:=range ma1522Inputs(b){
  b.Run(f.name+"/gate",func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){ma1522Decision=lzrcWorthTrying(f.body)}
  })
  b.Run(f.name+"/encode",func(b *testing.B){
    c:=newBlockCompressor(true,16);c.native=true;b.ReportAllocs()
    for b.Loop(){v,_:=c.encode(f.body);ma1522Size=len(v)}
  })
 }
}
