package main
import("bytes";"crypto/sha256";"fmt";"os";"reflect";"runtime";"slices";"testing";"time")
var snapshotSink2388 []int32
func TestBacklogScopedSelections2388(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 // Separate graph-wide allocation control: the exact noncontiguous four-node selection is the only relevant output.
 for _,n:=range []int{128,8192}{e:=&rgEval{sel:make([]int32,n)};for i:=range e.sel{e.sel[i]=int32(i%7)};part:=[]int32{int32(n-1),11,0,int32(n/2)}
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
   for range 512{var got []int32;if arm==0{x:=stockSnapshot2388(e,part);got=[]int32{x[part[0]],x[part[1]],x[part[2]],x[part[3]]};snapshotSink2388=x}else{x:=snapshotSel(e,part);got=x.choices;snapshotSink2388=got};for i,v:=range part{if got[i]!=e.sel[v]{t.Fatal("exact snapshot")}}}
   wall:=time.Since(start);runtime.ReadMemStats(&b);t.Logf("scope_only nodes=%d part=4 arm=%d rep=%d alloc=%d wall=%s",n,arm,rep,b.TotalAlloc-a.TotalAlloc,wall)
  }}
 }
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"));must(s.KeepVersions("source"))
 markers:=[]string{"func (s *Store) rgBuild(","func (g *rgGraph) generate(","func (s *Store) AuthorityOptimize(","func (s *Store) FileTreeCreate(","func (s *Store) AuthorityRevertAll(","func (s *Store) Transact("}
 var mans []manifestV1;var bodies [][]byte
 for _,owner:=range []int{191,199,207,215,223,231}{raw,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",owner));must(e);t.Logf("actual revision DF%d source_sha=%x",owner,sha256.Sum256(raw))
  for i,marker:=range markers{at:=bytes.Index(raw,[]byte(marker));if at<0{t.Fatal("source marker",owner,marker)};p:=bytes.Clone(raw[at:min(at+(128<<10),len(raw))]);en,e:=s.PutObject("source",fmt.Sprintf("history/%02d/source",i),p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);mans=append(mans,m);bodies=append(bodies,p)}
 }
 pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,AllowRep:true,Candidates:6,MinObject:4096,MaxDepth:3,MaxBases:2,Workers:2,Order:"newest"},Profile:"mixed",Algorithm:"global",Discovery:"region",MaxEvals:4096,JointPlacement:true,CohortExchange:true,noPlanCache:true}.norm()
 g,e:=s.rgBuild(t.Context(),pol);must(e);defer g.close();must(g.generate(t.Context()));g.markSurvivors();g.partition()
 cdc:=g.currentSel();opts,largest:=0,0
 for i,n:=range g.nodes{opts+=len(n.opts);for j,o:=range n.opts{if o.kind==rgCDC{cdc[i]=int32(j)}}}
 ec:=newRGEval(g,cdc);for i,n:=range g.nodes{if n.live{n.cdcRead=ec.readCost(int32(i));n.cdcWhole=g.wholeCost(ec,int32(i))}}
 for _,p:=range g.parts{largest=max(largest,len(p))};if len(g.nodes)<16||opts<=len(g.nodes){t.Fatal("native graph geometry")}
 t.Logf("nodes=%d options=%d partitions=%d largest=%d joint=%d",len(g.nodes),opts,len(g.parts),largest,len(g.joint))
 exact:=func(a,b *rgEval){if !slices.Equal(a.sel,b.sel)||!slices.Equal(a.req,b.req)||!slices.Equal(a.ref,b.ref)||!reflect.DeepEqual(a.users,b.users)||!slices.Equal(a.metaOf,b.metaOf)||!slices.Equal(a.wrOf,b.wrOf)||a.objective()!=b.objective()||a.retainedBytes()!=b.retainedBytes()||a.evals!=b.evals{t.Fatal("exact evaluation differs",a.evals,b.evals)}}
 for _,p:=range g.parts{if len(p)<2{continue};p=slices.Clone(p);slices.Reverse(p);a,b:=newRGEval(g,g.currentSel()),newRGEval(g,g.currentSel());sa,sb:=stockSnapshot2388(a,p),snapshotSel(b,p)
  for _,v:=range p{for j:=range g.nodes[v].opts{if a.allowed(v,int32(j))&&a.sel[v]!=int32(j){a.set(v,int32(j));b.set(v,int32(j));break}}};stockRestore2388(a,p,sa);restoreSel(b,p,sb);exact(a,b)
 }
 for _,alg:=range []string{"current","local","single","edmonds","global","oracle"}{
  for rep:=0;rep<2;rep++{var old,new *rgEval;var on,nn int;for k:=0;k<2;k++{arm:=(rep+k)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();var v *rgEval;var n int;if arm==0{v,n=g.stockSolve2388(alg,g.pol.ReadWeight);old,on=v,n}else{v,n=g.solve(alg,g.pol.ReadWeight);new,nn=v,n};wall:=time.Since(start);runtime.ReadMemStats(&b);t.Logf("native alg=%s arm=%d rep=%d selection=%v objective=%g alloc=%d wall=%s",alg,arm,rep,v.sel,v.objective(),b.TotalAlloc-a.TotalAlloc,wall)}
   if on!=nn{t.Fatal("oracle count")};exact(old,new)
  }
 }
 // Separate released-start clone still required; if actual outside depth constraints exist, compare them too.
 for _,p:=range g.parts{var pinned []int32;for _,v:=range p{if g.nodes[v].extDep>0{pinned=append(pinned,v)}};if len(pinned)>0{exact(g.stockReleased2388(ec,p,pinned),g.releasedSearch(ec,p,pinned))}}
 for i,m:=range mans{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,bodies[i]){t.Fatal("source proof")}}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
