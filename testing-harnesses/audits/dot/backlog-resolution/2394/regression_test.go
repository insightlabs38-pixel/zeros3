package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"os";"runtime";"slices";"testing";"time")
func TestBacklogBoundedPartSignature2394(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"));must(s.KeepVersions("source"))
 pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,Candidates:4,MinObject:4096,MaxDepth:3,MaxBases:1,Workers:2,Order:"newest"},Profile:"mixed",Discovery:"region",Algorithm:"global",MaxEvals:4096}.norm()
 pc:=s.newPlanCache(pol);if pc==nil{t.Fatal("actual plan cache unavailable")}
 check:=func(g *rgGraph,part []int32)([32]byte,bool){t.Helper();old,a:=g.stockPartSig2394(part);now,b:=g.partSig(part);if a!=b||old!=now{t.Fatal("exact signature",a,b)};if cap(g.partSigBytes)>256<<10||cap(g.partSigNodes)>1536{t.Fatal("bounded retention")};return now,b}
 for _,n:=range []int{32,512,2048}{
  g:=&rgGraph{pol:pol,pc:pc,model:rgDefaultModel,block:4096,nodes:make([]*rgNode,n),cphys:make([]int64,n),craw:make([]bool,n),cpend:make([]int64,n),ext:make([]int32,n)}
  part:=make([]int32,n)
  for i:=range n{var id [32]byte;binary.LittleEndian.PutUint64(id[:],uint64(i+1));part[i]=int32(n-1-i);g.cphys[i]=int64(4096+i);g.craw[i]=i%2==0;g.nodes[i]=&rgNode{sha:sha256.Sum256(id[:]),live:true,size:8192,opts:[]*rgOpt{{id:id,kind:rgCDC,comps:[]int32{int32(i)},write:123}}}}
  sig,ok:=check(g,part);if !ok{t.Fatal("synthetic exact identity")}
  rev:=slices.Clone(part);slices.Reverse(rev);again,ok:=check(g,rev);if !ok||again!=sig{t.Fatal("canonical order")}
  g.ext[0]++;changed,ok:=check(g,part);if !ok||changed==sig{t.Fatal("outside price binding")};g.ext[0]--
  orig:=g.nodes[0].opts[0].id;g.nodes[0].opts[0].id=[32]byte{};if _,ok=check(g,part);ok{t.Fatal("missing identity")};g.nodes[0].opts[0].id=orig
  check(g,part)
  for rep:=0;rep<3;rep++{for i:=0;i<2;i++{arm:=(rep+i)%2;runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
   for range 64{var x [32]byte;var ok bool;if arm==0{x,ok=g.stockPartSig2394(part)}else{x,ok=g.partSig(part)};if !ok||x!=sig{t.Fatal("panel exact")}}
   wall:=time.Since(start);runtime.ReadMemStats(&b);t.Logf("scope nodes=%d arm=%d rep=%d alloc=%d retained_bytes=%d retained_nodes=%d wall=%s",n,arm,rep,b.TotalAlloc-a.TotalAlloc,cap(g.partSigBytes),cap(g.partSigNodes),wall)
  }}
 }
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner")}
 var mans []manifestV1;var bodies [][]byte
 for _,owner:=range []int{203,211,219,227,231}{p,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",owner));must(e);for j,mark:=range []string{"func (s *Store) rgBuild(","func (g *rgGraph) generate(","func (s *Store) FileTreeCreate(","func (s *Store) AuthorityRevertAll("}{at:=bytes.Index(p,[]byte(mark));if at<0{t.Fatal("source marker")};b:=bytes.Clone(p[at:min(len(p),at+(128<<10))]);o,e:=s.PutObject("source",fmt.Sprintf("family/%d",j),b,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(o.manifestUUID,o.manifestSHA256);must(e);mans=append(mans,m);bodies=append(bodies,b)}}
 g,e:=s.rgBuild(t.Context(),pol);must(e);must(g.generate(t.Context()));g.markSurvivors();g.partition();count:=0;for _,p:=range g.parts{if _,ok:=check(g,p);ok{count++}}
 if count==0{t.Fatal("no actual cache-eligible part")};t.Logf("native eligible=%d parts=%d nodes=%d",count,len(g.parts),len(g.nodes));g.close()
 // Real cache lifecycle, not manufactured settled markers. Very high gain keeps actual settled partitions if feasible.
 pol.MinGain=.99;first,e:=s.AuthorityOptimize(t.Context(),pol);must(e);second,e:=s.AuthorityOptimize(t.Context(),pol);must(e)
 if first.Reuse==nil||second.Reuse==nil{t.Fatal("native cache lifecycle absent")}
 t.Logf("actual cache first_reuse=%+v second_reuse=%+v first_changes=%d second_changes=%d",first.Reuse,second.Reuse,len(first.Changes),len(second.Changes))
 if second.Reuse.SettledHits==0{t.Fatal("actual settled reuse not exercised")}
 for i,m:=range mans{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,bodies[i]){t.Fatal("real source proof")}}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
