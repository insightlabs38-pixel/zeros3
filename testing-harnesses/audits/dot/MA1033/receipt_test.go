package main

import ("testing";"bytes";"os";"io";"compress/gzip";"sync/atomic";"crypto/sha256";"slices";"reflect";"context";"runtime";"time";"encoding/json";"fmt")

var ma1033Mode,ma1033Graph,ma1033Refines atomic.Int64
func ma1033Data(t testing.TB, f string) []byte {
 t.Helper()
 fd,e:=os.Open("../../ma849/archives/"+f);if e!=nil{t.Fatal(e)}
 g,e:=gzip.NewReader(fd);if e!=nil{t.Fatal(e)}
 b,e:=io.ReadAll(io.LimitReader(g,224<<10));g.Close();fd.Close();if e!=nil{t.Fatal(e)}
 return b
}
func ma1033Fixtures(t testing.TB, f string) (objs [][]byte) {
 a:=ma1033Data(t,f)
 for i:=range 4 {
  b:=slices.Clone(a)
  for j:=i*(20<<10);j<len(b);j+=73<<10 { n:=min(len(b)-j,8192);copy(b[j:],genRandomBytes(int64(93+i+j),n)) }
  objs=append(objs,b)
 }
 b:=slices.Clone(a)
 for i:=range 112 {b[700+i*1703]^=byte(i+7)}
 return append(objs,b)
}
func ma1033Direct(t testing.TB,kind int) ([]dwDcoreOp,*dwDcoreIndex) {
 src:=genRandomBytes(44881,64<<10)
 x,e:=dwDcoreBuildIndex([][]byte{src},dwDcoreDefaultParams());if e!=nil{t.Fatal(e)}
 other:=genRandomBytes(114797,80<<10)
 var ops []dwDcoreOp
 for i:=range 1024 {
  var v dwDcoreOp
  at:=int64(i*80)
  switch {
  case kind==0 || (kind==1 && i%12!=0):v=dwDcoreOp{TPos:at,Base:0,N:80,Off:int64(i)}
  case kind==2 && i%3==0:v=dwDcoreOp{TPos:at,Base:-1,N:80,Lit:src[i*7:i*7+80]}
  default:v=dwDcoreOp{TPos:at,Base:-1,N:80,Lit:other[i*79:i*79+80]}
  }
  ops=append(ops,v)
 }
 return ops,x
}
func TestMA1033RefineExact(t *testing.T) {
 for i:=range 5 {
  ops,x:=ma1033Direct(t,i)
  if i==4 {ops[0].Base=-4;ops[0].Off=6}
  orig,s:=ma1033OldRefine(ops,x,1)
  for _,mode:=range []int64{0,1,2,7} {
   ma1033Mode.Store(mode)
   got,g:=authRefine(ops,x,1)
   if s!=g||!reflect.DeepEqual(orig,got) {t.Fatalf("refine kind=%d mode=%d saved=%d/%d",i,mode,s,g)}
  }
 }
}
func TestMA1033GraphExact(t *testing.T) {
 for _,f:=range []string{"jq-1.8.1.tar.gz","release-1.29.4.tar.gz","curl-8_17_0.tar.gz"} {
  obj:=ma1033Fixtures(t,f)
  var fingerprints [2][32]byte
  for round:=range 3 {
   for _,mode:=range [][]int64{{0,1,2,7,0},{7,0,1,2,0},{0,2,0,7,1}}[round] {
    ma1033Mode.Store(mode)
    l:=newAuthLab(t)
    for i,b:=range obj {l.put(fmt.Sprintf("cohort-%02d",i),b)}
    p:=OptimizePolicy{AuthPolicy:AuthPolicy{Order:"oldest",MaxDepth:2,MaxBases:3,AllowDelta:true},Profile:"archive",Discovery:"sketch",Locality:[]int{0}}
    p.Bucket="b"
    for i:=range 2 {
     p.Apply=i==1
     g0,h0:=ma1033Graph.Load(),ma1033Refines.Load()
     var m,n runtime.MemStats;runtime.ReadMemStats(&m);start:=time.Now()
     v,e:=l.s.AuthorityOptimize(context.Background(),p)
     wall:=time.Since(start);runtime.ReadMemStats(&n);if e!=nil{t.Fatal(e)}
     q:=ma1033Graph.Load()-g0;h:=ma1033Refines.Load()-h0
     if q==0||h==0||v.Encodes<2{t.Fatalf("fixture %s did not exercise kept estimates (%d %d %d)",f,q,h,v.Encodes)}
     if p.Apply&&(v.Applied<1||v.Failed!=0){t.Fatalf("expected materialized delta: %+v",v)}
     rec:=struct{Options,Encodes,Applied int; Planned,Local OptimizeState; Changes []OptimizeChange}{v.Options,v.Encodes,v.Applied,v.Planned,v.Local,v.Changes}
     b,e:=json.Marshal(rec);if e!=nil{t.Fatal(e)}
     d:=sha256.Sum256(b)
     if round==0&&mode==0&&fingerprints[i]==([32]byte{}){fingerprints[i]=d}
     if d!=fingerprints[i]{t.Fatalf("plan mode=%d round=%d apply=%v got %x want %x",mode,round,p.Apply,d,fingerprints[i])}
     t.Logf("MA1033 f=%s r=%d m=%d apply=%v graph=%d refinements=%d bytes=%d allocs=%d ns=%d hash=%x",f,round,mode,p.Apply,q,h,n.TotalAlloc-m.TotalAlloc,n.Mallocs-m.Mallocs,wall.Nanoseconds(),d)
    }
    l.close();l.open();l.exact("reopened exact refinement")
    for i,b:=range obj { got:=gf2SignedReader(t,l)(fmt.Sprintf("cohort-%02d",i),333,4096);if !bytes.Equal(got,b[333:333+4096]){t.Fatal("signed range differs")} }
    l.close(); if e:=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
   }
  }
 }
}
var ma1033Ops []dwDcoreOp
var ma1033Saved int64
func BenchmarkMA1033(b *testing.B) {
 for i,name:=range []string{"copy-only","few-misses","mixed","literal-misses"} {
  ops,x:=ma1033Direct(b,i)
  for j,m:=range []int64{0,2,7,0}{
   b.Run(fmt.Sprintf("%s/%d-%d",name,j,m),func(b *testing.B){
    ma1033Mode.Store(m);b.ReportAllocs();for b.Loop(){ma1033Ops,ma1033Saved=authRefine(ops,x,1)}
   })
  }
 }
}
