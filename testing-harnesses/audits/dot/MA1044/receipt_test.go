package main

import ("testing";"bytes";"crypto/sha256";"reflect";"fmt";"math/rand";"os";"io";"compress/gzip")

func ma1044Picked(w int)byte {
 for a:=range 256 {
  if (dwDcore_rollInit(bytes.Repeat([]byte{byte(a)},w))*dwDcore_sampleK)>>(64-5)==0{return byte(a)}
 }
 panic("no fixture byte")
}
func ma1044Fixture(t testing.TB,k string,n int)[]byte {
 t.Helper()
 if k=="real" {
  f,e:=os.Open("../../ma808/inputs/git.tar.gz");if e!=nil{t.Fatal(e)}
  z,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)}
  a,e:=io.ReadAll(io.LimitReader(z,int64(n)));z.Close();f.Close();if e!=nil{t.Fatal(e)}
  return a
 }
 q:=make([]byte,n)
 rng:=rand.New(rand.NewSource(19989))
 if k=="random" {rng.Read(q);return q}
 if k=="zero"{return q}
 c:=ma1044Picked(16)
 for i:=range q {q[i]=c}
 if k=="nearly" {for i:=10343;i+93<n;i+=1<<20 {rng.Read(q[i:i+93])}}
 if k=="mixed" {for i:=256<<10;i+12000<n;i+=1<<20 {rng.Read(q[i:i+12000])}}
 return q
}
func TestMA1044Exact(t *testing.T) {
 for _,k:=range []string{"real","uniform","nearly","mixed","random","zero"} {
  b:=ma1044Fixture(t,k,4<<20+257)
  h:=sha256.Sum256(b);r:=bytes.NewReader(b)
  for _,w:=range []int{4,16,63} {
   p:=dwDcoreDefaultParams();p.Window=w;p.MaxAnchors=(1<<17)+64
   for _,s:=range []int{1,4,16} {
    p.Slots=s
    var known *[32]byte;if w!=63{known=&h}
    a,e:=dwDcoreBuildWIndex(r,int64(len(b)),p,4,known);if e!=nil{t.Fatal(e)}
    for _,m:=range []int{1,2,3}{
     q,e:=ma1044Build(r,int64(len(b)),p,4,known,m);if e!=nil||!reflect.DeepEqual(q,a){t.Fatalf("kind=%s w=%d slots=%d mode=%d differs %v",k,w,s,m,e)}
    }
   }
  }
 }
 if ma1044Uniform.Load()==0||ma1044Armed.Load()==0{t.Fatal("test missed a branch")}
}
var ma1044R *dwDcoreWIndex
func BenchmarkMA1044(b *testing.B) {
 for _,k:=range []string{"real","uniform","nearly","mixed","random","zero"} {
  raw:=ma1044Fixture(b,k,32<<20);h:=sha256.Sum256(raw);r:=bytes.NewReader(raw)
  p:=dwDcoreDefaultParams();p.MaxAnchors=1<<20
  for j,m:=range []int{-1,1,2,3,-1} {
   b.Run(fmt.Sprintf("%s/%d-mode%d",k,j,m),func(b *testing.B){
    b.ReportAllocs();b.SetBytes(int64(len(raw)))
    for b.Loop(){
     var e error
     if m<0{ma1044R,e=dwDcoreBuildWIndex(r,int64(len(raw)),p,4,&h)}else{ma1044R,e=ma1044Build(r,int64(len(raw)),p,4,&h,m)}
     if e!=nil{b.Fatal(e)}
    }
    b.ReportMetric(float64(ma1044R.Anchors),"anchors")
   })
  }
 }
}
