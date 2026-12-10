package main

import("testing";"bytes";"compress/gzip";"os";"io";"fmt";"math/rand";"reflect";"sync/atomic")
var ma1070Mode atomic.Int64
func ma1070Corpus(t testing.TB,k string,n int) []byte {
 t.Helper()
 if k=="git"||k=="libarchive" {
  f,e:=os.Open("../../ma808/inputs/"+k+".tar.gz");if e!=nil{t.Fatal(e)}
  d,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
  q,e:=io.ReadAll(io.LimitReader(d,int64(n)));d.Close();f.Close();if e!=nil{t.Fatal(e)}
  return q
 }
 q:=make([]byte,n);r:=rand.New(rand.NewSource(911044))
 switch k {
 case "random":r.Read(q)
 case "text", "periodic":
  s:=[]byte("prepare exact blocks at deterministic widths. every block keeps the same representation and history across restores. ")
  if k=="periodic"{s=[]byte("123457")}
  for i:=0;i<len(q); {i+=copy(q[i:],s)}
 case "ranged":
  for i:=0;i<len(q);i+=4096 {if i%3==0{r.Read(q[i:min(len(q),i+4096)])} else if i>16384 {copy(q[i:],q[i-16384:i-12288])}}
 }
 return q
}
func TestMA1070DecodeTraceExact(t *testing.T){
 if e:=hcBrotliEnsureDict();e!=nil{t.Fatal(e)}
 for _,k:=range []string{"git","libarchive","random","text","periodic","ranged"}{
  x:=ma1070Corpus(t,k,110000)
  for _,q:=range []int{5,7,9}{
   z,e:=hcBrotliz3Encode(x,q,20);if e!=nil{t.Fatal(e)}
   ma1070Mode.Store(0)
   a,ref,e:=hcBrotliz3DecodeTrace(z,len(x));if e!=nil||!bytes.Equal(a,x){t.Fatal("stock encode/decode",e)}
   for _,m:=range []int64{1,2,4,7} {
    ma1070Mode.Store(m)
    b,tr,e:=hcBrotliz3DecodeTrace(z,len(x));if e!=nil||!reflect.DeepEqual(tr,ref)||!bytes.Equal(b,x){t.Fatalf("trace %s q%d m%d %v",k,q,m,e)}
    c,e:=hcBrotliz3Decode(z,len(x));if e!=nil||!bytes.Equal(x,c){t.Fatalf("plain %s q%d m%d %v",k,q,m,e)}
   }
  }
 }
}
var ma1070Sink []byte
func BenchmarkMA1070(b *testing.B){
 if e:=hcBrotliEnsureDict();e!=nil{b.Fatal(e)}
 for _,k:=range []string{"git","libarchive","random","text","periodic","ranged"}{
  x:=ma1070Corpus(b,k,512<<10);ma1070Mode.Store(0)
  z,e:=hcBrotliz3Encode(x,8,22);if e!=nil{b.Fatal(e)}
  for j,m:=range []int64{0,1,2,4,7,0} {
   b.Run(fmt.Sprintf("%s/%d-mode%d",k,j,m),func(b *testing.B){
    ma1070Mode.Store(m);b.SetBytes(int64(len(x)));b.ReportAllocs()
    for b.Loop(){ma1070Sink,e=hcBrotliz3Decode(z,len(x));if e!=nil{b.Fatal(e)}}
   })
  }
 }
}
