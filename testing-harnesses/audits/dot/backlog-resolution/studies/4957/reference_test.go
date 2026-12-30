package main
import("bytes";"context";"crypto/sha256";"fmt";"os";"path/filepath";"runtime";"slices";"testing";"time")
type shellSample4957 struct {g *rgGraph;nd *rgNode;bases []int32;ps []authPiece;n int64}
func shellStock4957(x shellSample4957)(int64,error){
 rec:=authRecord{SHA:x.nd.sha,Size:x.nd.size,Gen:1,Form:authFormDelta,Depth:1,Sketch:make([]uint64,16),Pieces:x.ps}
 for _,b:=range x.bases{rec.Bases=append(rec.Bases,xdBaseRef{x.g.nodes[b].sha,x.g.nodes[b].size})}
 y,e:=rec.marshal();return int64(len(y)),e
}
func TestBacklogDeltaShell4957(t *testing.T){
 defer func(){rgShellObserve4957=nil}()
 goRoot:=os.Getenv("ZS_GO_ROOT")
 family:=[]string{"rewrite386.go","rewriteAMD64.go","rewriteARM.go","rewriteARM64.go","rewriteMIPS.go","rewritePPC64.go","rewriteRISCV64.go","rewriteS390X.go"}
 var real [][]byte
 for _,name:=range family{b,e:=os.ReadFile(filepath.Join(goRoot,"src/cmd/compile/internal/ssa",name));if e!=nil{t.Fatal(e)};b=b[:min(len(b),384<<10)];real=append(real,b);t.Logf("authentic %s %d %x",name,len(b),sha256.Sum256(b))}
 raw,e:=os.ReadFile("/tmp/zs-base235/zeros3.go");if e!=nil{t.Fatal(e)}
 var ladder [][]byte
 for i:=0;i<8;i++{p:=bytes.Clone(raw[100000:100000+(512<<10)]);for j:=i*211;j<len(p);j+=4096{p[j]^=byte(i+1)};if i>3{copy(p[32768*i:],raw[200000+i*4096:200000+i*4096+65536])};ladder=append(ladder,p);t.Logf("controlled ladder %d %d %s",i,len(p),fmt.Sprintf("%x",sha256.Sum256(p)))}
 // Graph generation stays native; no replaced discovery, codec, cost, or solver.
 var cases []shellSample4957
 for panel,arr:=range [][][]byte{real,ladder}{
  s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};if e=s.CreateBucket("source");e!=nil{t.Fatal(e)}
  for i,b:=range arr{if _,e=s.PutObject("source",fmt.Sprintf("v%02d",i),b,"application/octet-stream",nil);e!=nil{t.Fatal(e)}}
  pol:=(OptimizePolicy{AuthPolicy:AuthPolicy{Order:"archive",AllowDelta:true,MinObject:1,Candidates:3,Workers:2},Profile:"archive",noPlanCache:true}).norm()
  g,e:=s.rgBuild(context.Background(),pol);if e!=nil{t.Fatal(e)}
  var span time.Duration;var calls,pieces,largest int
  rgShellObserve4957=func(g *rgGraph,nd *rgNode,bases []int32,ps []authPiece,n int64,ns time.Duration){
   y,e:=rgDeltaShellSize(g,nd,bases,ps);if e!=nil||y!=n{t.Fatalf("real exact shell %d vs %d %v",y,n,e)};calls++;pieces+=len(ps);largest=max(largest,len(ps));span+=ns
   cases=append(cases,shellSample4957{g,nd,slices.Clone(bases),slices.Clone(ps),n})
  }
  start:=time.Now();e=g.generate(context.Background());wall:=time.Since(start);rgShellObserve4957=nil;if e!=nil{t.Fatal(e)};if calls==0{t.Fatal("no native shell events")}
  t.Logf("panel=%d graph=%s stock-shell=%s calls=%d pieces=%d max=%d",panel,wall,span,calls,pieces,largest)
  if e=s.Close();e!=nil{t.Fatal(e)}
 }
 // Exact wire boundary controls including the predecessor's uint64 conversions.
 gn:=&rgGraph{nodes:[]*rgNode{{size:1},{size:127},{size:128},{size:-1}}}
 for _,n:=range []int64{1,127,128,16383,16384,1<<44,-1}{for _,count:=range []int{0,1,127,128,1025}{
  ps:=make([]authPiece,count);for i:=range ps{ps[i].Len=[]int64{0,1,127,128,16383,16384,-1}[i%7]}
  x:=shellSample4957{gn,&rgNode{size:n},[]int32{0,1,2,3},ps,0}
  a,e:=shellStock4957(x);b,f:=rgDeltaShellSize(x.g,x.nd,x.bases,x.ps);if a!=b||(e!=nil)!=(f!=nil){t.Fatal(n,count,a,b,e,f)}
 }}
 // Fixed real events, no warm-cache admission changes. Alternate paired order.
 for pair:=0;pair<5;pair++{for flip:=0;flip<2;flip++{
  candidate:=(pair+flip)%2==1;runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);t0:=time.Now();var check int64
  for rep:=0;rep<2000;rep++{for _,x:=range cases{var n int64;var e error;if candidate{n,e=rgDeltaShellSize(x.g,x.nd,x.bases,x.ps)}else{n,e=shellStock4957(x)};if e!=nil||n!=x.n{t.Fatal("replay",n,x.n,e)};check+=n}}
  wall:=time.Since(t0);runtime.ReadMemStats(&m1);t.Logf("pair=%d candidate=%t events=%d bytes=%d allocs=%d wall=%s exact-price-sum=%d",pair,candidate,len(cases)*2000,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,wall,check)
 }}
}
