package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"os";"reflect";"runtime";"slices";"testing";"time")
func oracleGraph2393(n int)*rgGraph{
 p:=OptimizePolicy{Profile:"archive",Algorithm:"oracle",MaxEvals:8};p.MaxDepth=8
 g:=&rgGraph{pol:p,model:rgDefaultModel,block:4096,nodes:make([]*rgNode,n),ext:make([]int32,2*n),cphys:make([]int64,2*n),clen:make([]int64,2*n),craw:make([]bool,2*n),cprice:make([]int64,2*n),cpacked:make([]bool,2*n),csha:make([][32]byte,2*n),cprog:make([]byte,2*n),cpend:make([]int64,2*n)}
 for i:=range n{a,b:=int32(2*i),int32(2*i+1);g.cphys[a],g.cphys[b]=int64(12003+i%29),int64(9477+i%22);const L=32<<10;g.clen[a],g.clen[b]=L,L;g.craw[a],g.craw[b]=i%2==0,i%7==0;binary.LittleEndian.PutUint64(g.csha[a][:],uint64(a)+1);binary.LittleEndian.PutUint64(g.csha[b][:],uint64(b)+1)
  old:=&rgOpt{kind:rgCDC,cur:true,comps:[]int32{a},meta:int64(73+i%23),pieces:[]int32{a},units:[]rgUnit{{tpos:0,tend:L,p0:0,p1:1}},chunky:true}
  next:=&rgOpt{kind:rgCDC,comps:[]int32{b},pieces:[]int32{b},units:[]rgUnit{{tpos:0,tend:L,p0:0,p1:1}},chunky:true}
  nd:=&rgNode{size:L,live:true,opts:[]*rgOpt{old,next}};binary.LittleEndian.PutUint64(nd.sha[:],uint64(i+1));g.nodes[i]=nd
 };g.partition();return g
}
func TestBacklogScopedOracle2393(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 equal:=func(a,b *rgEval){if !slices.Equal(a.sel,b.sel)||!slices.Equal(a.req,b.req)||!slices.Equal(a.ref,b.ref)||!reflect.DeepEqual(a.users,b.users)||a.objective()!=b.objective()||a.retainedBytes()!=b.retainedBytes()||a.evals!=b.evals{t.Fatal("exact oracle differs")}}
 for _,n:=range []int{128,8192}{
  g:=oracleGraph2393(n);part:=[]int32{int32(n-1),11,0,int32(n/2)}
  a,b:=newRGEval(g,g.currentSel()),newRGEval(g,g.currentSel());if a.stockOracle2393(part,16)!=b.oracle(part,16){t.Fatal("scope decision")};equal(a,b);for _,v:=range part{if b.sel[v]!=1{t.Fatal("scope optimum")}}
  if a.stockOracle2393(part,3)||b.oracle(part,3){t.Fatal("limit refusal")};equal(a,b)
  for rep:=0;rep<3;rep++{for k:=0;k<2;k++{arm:=(rep+k)%2;e:=newRGEval(g,g.currentSel());runtime.GC();var x,y runtime.MemStats;runtime.ReadMemStats(&x);start:=time.Now()
   for range 64{for _,v:=range part{e.set(v,0)};var ok bool;if arm==0{ok=e.stockOracle2393(part,16)}else{ok=e.oracle(part,16)};if !ok{t.Fatal("scope admitted")};for _,v:=range part{if e.sel[v]!=1{t.Fatal("scope repeated optimum")}}}
   wall:=time.Since(start);runtime.ReadMemStats(&y);t.Logf("scope nodes=%d part=4 arm=%d rep=%d evals=%d alloc=%d wall=%s",n,arm,rep,e.evals,y.TotalAlloc-x.TotalAlloc,wall)
  }}
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"));must(s.KeepVersions("source"))
 markers:=[]string{"func (s *Store) rgBuild(","func (g *rgGraph) generate(","func (s *Store) AuthorityOptimize(","func (s *Store) FileTreeCreate(","func (s *Store) AuthorityRevertAll(","func (s *Store) Transact("}
 var mans []manifestV1;var bodies [][]byte
 for _,owner:=range []int{203,211,219,227,231}{raw,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",owner));must(e);t.Logf("actual DF%d sha=%x",owner,sha256.Sum256(raw));for i,mk:=range markers{at:=bytes.Index(raw,[]byte(mk));if at<0{t.Fatal("missing source")};b:=bytes.Clone(raw[at:min(at+(96<<10),len(raw))]);o,e:=s.PutObject("source",fmt.Sprintf("history/%02d",i),b,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(o.manifestUUID,o.manifestSHA256);must(e);mans=append(mans,m);bodies=append(bodies,b)}}
 pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,AllowRep:true,Candidates:6,MinObject:4096,MaxDepth:3,MaxBases:2,Workers:2,Order:"newest"},Profile:"mixed",Algorithm:"global",Discovery:"region",MaxEvals:4096,noPlanCache:true}.norm()
 g,e:=s.rgBuild(t.Context(),pol);must(e);defer g.close();must(g.generate(t.Context()));g.markSurvivors();g.partition()
 cdc:=g.currentSel();for i,n:=range g.nodes{for j,o:=range n.opts{if o.kind==rgCDC{cdc[i]=int32(j)}}};ec:=newRGEval(g,cdc);for i,n:=range g.nodes{if n.live{n.cdcRead=ec.readCost(int32(i));n.cdcWhole=g.wholeCost(ec,int32(i))}}
 tested,movable:=0,0
 for _,p:=range g.parts{q:=slices.Clone(p);slices.Reverse(q);a,b:=newRGEval(g,g.currentSel()),newRGEval(g,g.currentSel());x,y:=a.stockOracle2393(q,1<<10),b.oracle(q,1<<10);if x!=y{t.Fatal("native oracle admission")};equal(a,b);tested++;if x&&len(q)>1{movable++};if a.stockOracle2393(q,0)!=b.oracle(q,0){t.Fatal("native limit control")};equal(a,b)}
 if movable==0{for _,p:=range g.parts{if len(p)>1{q:=[]int32{p[len(p)-1],p[0]};a,b:=newRGEval(g,g.currentSel()),newRGEval(g,g.currentSel());if !a.stockOracle2393(q,1<<10)||!b.oracle(q,1<<10){t.Fatal("actual scoped subset admission")};equal(a,b);movable++;t.Log("actual controlled noncontiguous two-node subset (whole-part cap refused)");break}}};if tested==0||movable==0{t.Fatal("native multi-node oracle not exercised",tested,movable)};t.Logf("actual native nodes=%d parts=%d multi_node_oracles=%d",len(g.nodes),tested,movable)
 for i,m:=range mans{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,bodies[i]){t.Fatal("actual source proof")}};v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
