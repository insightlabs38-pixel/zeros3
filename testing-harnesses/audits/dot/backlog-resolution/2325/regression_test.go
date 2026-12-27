package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "slices"
 "testing"
 "time"
)
func TestBacklogActualCapFrontier2325(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"));must(s.KeepVersions("source"))
 markers:=[]string{"func (s *Store) rgBuild(","func (g *rgGraph) generate(","func (s *Store) AuthorityOptimize(","func openAuthSimilarityRun(","func (s *Store) FileTreeCreate(","func (s *Store) FileTreeApply(","func (s *Store) AuthorityRevertAll(","func (s *Store) authLoad(","func unmarshalRepRoot(","func (s *Store) repConstructAt(","func (s *Store) Transact(","func (g *rgGraph) readTab("}
 var mans []manifestV1;var bodies [][]byte
 for _,owner:=range []int{203,211,219,227}{
  raw,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-base%d/zeros3.go",owner));must(e);t.Logf("actual revision DF%d source_sha=%x",owner,sha256.Sum256(raw))
  for i,marker:=range markers{at:=bytes.Index(raw,[]byte(marker));if at<0{t.Fatal("missing actual stable marker",owner,marker)};p:=bytes.Clone(raw[at:min(at+(96<<10),len(raw))])
   en,e:=s.PutObject("source",fmt.Sprintf("history/%02d",i),p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);mans=append(mans,m);bodies=append(bodies,p)
  }
 }
 pol:=OptimizePolicy{AuthPolicy:AuthPolicy{AllowDelta:true,AllowRep:true,Candidates:6,MinObject:4096,MaxDepth:3,MaxBases:2,Workers:2,Order:"newest"},Profile:"mixed",Algorithm:"global",Discovery:"region",MaxEvals:32768,JointPlacement:true,CohortExchange:true,noPlanCache:true}.norm()
 start:=time.Now();g,e:=s.rgBuild(t.Context(),pol);must(e);defer g.close();must(g.generate(t.Context()));g.markSurvivors();g.partition()
 cdc:=g.currentSel();var opts,largest int
 for i,n:=range g.nodes{opts+=len(n.opts);for j,o:=range n.opts{if o.kind==rgCDC{cdc[i]=int32(j)}}}
 ec:=newRGEval(g,cdc);for i,n:=range g.nodes{if n.live{n.cdcRead=ec.readCost(int32(i));n.cdcWhole=g.wholeCost(ec,int32(i))}}
 for _,p:=range g.parts{largest=max(largest,len(p))}
 t.Logf("actual histories=%d nodes=%d opts=%d partitions=%d largest=%d joint_groups=%d prefix_generation=%s",len(mans),len(g.nodes),opts,len(g.parts),largest,len(g.joint),time.Since(start))
 if len(g.nodes)<16||opts<=len(g.nodes){t.Fatal("actual native graph not sufficiently diverse")}
 var hi []int32;var highCost float64
 for _,cap:=range []int64{32768,64,256,1024,4096,16384,32768}{
  g.pol.MaxEvals=cap;start:=time.Now();ev,_:=g.solve("global",g.pol.ReadWeight);wall:=time.Since(start)
  for _,p:=range g.parts{if !ev.feasibleAll(p){t.Fatal("native solver produced infeasible state",cap)}}
  var selectedJoint int;for _,grp:=range g.joint{ok:=true;for _,x:=range grp{if ev.sel[x.v]!=x.o{ok=false;break}};if ok{selectedJoint++}}
  cost:=ev.objective();if cap==32768{if hi==nil{hi=slices.Clone(ev.sel);highCost=cost}else if !slices.Equal(hi,ev.sel)||highCost!=cost{t.Fatal("repeated high cap drift")}}
  t.Logf("nominal_per_partition_cap=%d actual_total_evals=%d objective=%f retained=%d selected_joint=%d wall=%s",cap,ev.evals,cost,ev.retainedBytes(),selectedJoint,wall)
 }
 for i,m:=range mans{p,e:=s.manifestBytes(m);must(e);if !bytes.Equal(p,bodies[i]){t.Fatal("exact actual history")}}
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
