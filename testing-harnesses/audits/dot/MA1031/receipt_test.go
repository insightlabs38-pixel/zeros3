package main

import ("testing";"math/rand";"crypto/sha256";"reflect";"slices";"os")

func ma1031Fixture(t testing.TB, kind, n int) []dwDcoreOp {
 t.Helper()
 r:=rand.New(rand.NewSource(674442))
 b:=make([]byte,32768);r.Read(b)
 var o []dwDcoreOp
 switch kind {
 case 0: for i:=0;i<n;i++ {o=append(o,dwDcoreOp{Base:123,N:int64(i+15),Off:int64(i*17)})}
 case 1: for i:=0;i<n;i++ {o=append(o,dwDcoreOp{Base:(i*3)%4,N:int64(i+15),Off:int64(i*17)}); if i%5==0{o=append(o,dwDcoreOp{Base:-1,N:16,Lit:b[i%64:i%64+16]})}}
 case 2: for i:=0;i<n;i++ {o=append(o,dwDcoreOp{Base:(i*7)%139,N:int64(i+15),Off:int64(i*17)})}; o=append(o,dwDcoreOp{Base:-1,N:int64(len(b)),Lit:b})
 case 3: for i:=0;i<n;i++ {o=append(o,dwDcoreOp{Base:-1,N:int64(i%17+16),Lit:b[:i%17+16]})}
 case 4: o=[]dwDcoreOp{{Base:-1,N:int64(len(b)),Lit:b}}
 }
 return o
}
func TestMA1031EstimatorExact(t *testing.T) {
 r:=rand.New(rand.NewSource(4766))
 check:=func(o []dwDcoreOp) {
  got,want:=dwDcoreStats(o),ma1031OldStats(o); if got!=want||dwDcoreLiteralBytes(o)!=want.LitBytes {t.Fatalf("stats got=%+v want=%+v",got,want)}
  var h [][32]byte
  for _,p:=range o {if len(p.Lit)>0 {h=append(h,sha256.Sum256(p.Lit))}}
  if got.LitBytes<8<<20 {
   for _,cfg:=range []dwDcoreEstimateOpts{{},{Entropy:true},{SampleBytes:512,Slices:3},{SampleBytes:64,Slices:32}} {
    if a,b:=dwDcoreEstimateProgram(o,cfg),ma1031OldEstimate(o,cfg);a!=b {t.Fatalf("estimate cfg %+v: got %+v want %+v",cfg,a,b)}
   }
  }
  for _,p:=range o {if len(p.Lit)>0 {if h[0]!=sha256.Sum256(p.Lit) {t.Fatal("literal modified")};h=h[1:]}}
 }
 for k:=range 5 {for _,n:=range []int{0,1,8,16,140,256,1024} {check(ma1031Fixture(t,k,n))}}
 for n:=range 301 {
  data:=make([]byte,12+n); r.Read(data)
  var o []dwDcoreOp
  for i:=0;i<n%147;i++ { v:=r.Intn(145)-5; nn:=int64(1+r.Intn(len(data)));p:=dwDcoreOp{Base:v,Off:r.Int63(),N:nn};if v<0{p.Lit=data[:nn]};o=append(o,p) }
  check(o)
 }
 for _,n:=range []int64{0,1,63,64,127,128,1<<21,4<<20,4<<20+1,8<<20-1} {
   check([]dwDcoreOp{{Base:-1,N:n,Lit:make([]byte,n)}})
 }
 for _, f:=range []string{"jq-1.8.1.tar.gz","release-1.29.4.tar.gz","curl-8_17_0.tar.gz"} {
  data,e:=os.ReadFile("../../ma849/archives/"+f);if e!=nil {t.Fatal(e)}
  prm:=dwDcoreDefaultParams();prm.MaxAnchors=1<<17
  m,e:=dwDcoreBuildIndex([][]byte{data[:min(len(data),512<<10)]},prm);if e!=nil {t.Fatal(e)}
  src:=data[:min(len(data),512<<10)];target:=slices.Clone(src);copy(target[32<<10:],target[5<<10:7<<10]); for i:=300;i<len(target);i+=4096 {target[i]^=45}
  o:=m.MatchLocal(target,0);check(o)
  if len(o)<2||reflect.DeepEqual(src,target) {t.Fatalf("%s fixture did not exercise",f)}
  t.Logf("%s ops=%d stats=%+v",f,len(o),dwDcoreStats(o))
 }
}

var ma1031StatsSink dwDcoreProgStats
var ma1031EstSink dwDcoreEstimate
var ma1031LitSink int64
func BenchmarkMA1031(b *testing.B) {
 for k,name:=range []string{"copy-one","copy-four","many","fragmented","single-literal"} {
  o:=ma1031Fixture(b,k,1024)
  b.Run(name,func(b *testing.B){
   b.Run("stats-old",func(b *testing.B){b.ReportAllocs();for b.Loop(){ma1031StatsSink=ma1031OldStats(o)}})
   b.Run("stats-new",func(b *testing.B){b.ReportAllocs();for b.Loop(){ma1031StatsSink=dwDcoreStats(o)}})
   b.Run("estimate-old",func(b *testing.B){b.ReportAllocs();for b.Loop(){ma1031EstSink=ma1031OldEstimate(o,dwDcoreEstimateOpts{})}})
   b.Run("estimate-new",func(b *testing.B){b.ReportAllocs();for b.Loop(){ma1031EstSink=dwDcoreEstimateProgram(o,dwDcoreEstimateOpts{})}})
   b.Run("lit-only",func(b *testing.B){b.ReportAllocs();for b.Loop(){ma1031LitSink=dwDcoreLiteralBytes(o)}})
  })
 }
}
