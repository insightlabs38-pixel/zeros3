package main
import ("testing";"bytes";"reflect";"crypto/sha256";"math/rand";"math/bits";"fmt")

func ma1042Samples(w int) (byte, []byte) {
 // Pick a deterministic sampled periodic anchor at the test's sampling rate.
 for a:=range 256 {
  b:=bytes.Repeat([]byte{byte(a)},w)
  if (dwDcore_rollInit(b)*dwDcore_sampleK)>>(64-5)==0{return byte(a),b}
 }
 return 0,make([]byte,w)
}
func ma1042Fixture(t testing.TB,k string,n int) []byte {
 t.Helper()
 b:=make([]byte,n)
 r:=rand.New(rand.NewSource(1033761))
 if k=="uniform"||k=="mixed" {
  c,_:=ma1042Samples(16)
  for i:=range b {b[i]=c}
  if k=="mixed" {for i:=1<<20;i+97<n;i+=1<<20{r.Read(b[i:i+97])}}
 } else if k=="periodic"{
  for i:=range b {b[i]=byte((37*i+7)%113)}
 } else {r.Read(b)}
 return b
}
func TestMA1042Exact(t *testing.T) {
 for _,k:=range []string{"uniform","mixed","periodic","random"} {
  raw:=ma1042Fixture(t,k,3<<20+77)
  r:=bytes.NewReader(raw);h:=sha256.Sum256(raw)
  for _,slots:=range []int{1,4,16} {
   for _,w:=range []int{4,16,64} {
    p:=dwDcoreDefaultParams();p.Slots=slots;p.Window=w;p.MaxAnchors=1<<16
    x,e:=dwDcoreBuildWIndex(r,int64(len(raw)),p,3,&h);if e!=nil{t.Fatal(e)}
    for _,mode:=range []int{1,2}{
     y,e:=ma1042Build(r,int64(len(raw)),p,3,&h,mode)
     if e!=nil||!reflect.DeepEqual(x,y){t.Fatalf("%s slots=%d window=%d mode=%d %v",k,slots,w,mode,e)}
    }
   }
  }
 }
}
var ma1042X *dwDcoreWIndex
func BenchmarkMA1042(b *testing.B) {
 for _,f:=range []string{"uniform","mixed","periodic","random"} {
  raw:=ma1042Fixture(b,f,32<<20)
  r:=bytes.NewReader(raw);h:=sha256.Sum256(raw)
  p:=dwDcoreDefaultParams();p.MaxAnchors=1<<20
  logSample:=max(0,bits.Len64(uint64(len(raw)/p.MaxAnchors))-1)
  if f=="uniform"&&(dwDcore_rollInit(raw[:p.Window])*dwDcore_sampleK)>>(64-logSample)!=0 {
   b.Fatal("uniform case did not select its repeated anchor")
  }
  for j,m:=range []int{-1,1,2,-1} {
   b.Run(fmt.Sprintf("%s/%d-mode%d",f,j,m),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(raw)))
    for b.Loop(){
     var e error
     if m<0{ma1042X,e=dwDcoreBuildWIndex(r,int64(len(raw)),p,3,&h)}else{ma1042X,e=ma1042Build(r,int64(len(raw)),p,3,&h,m)}
     if e!=nil{b.Fatal(e)}
    }
    b.ReportMetric(float64(ma1042X.Anchors),"anchors")
   })
  }
 }
}
