package main
import("bytes";"crypto/sha256";"fmt";"os";"reflect";"slices";"testing")
func TestBacklogNativePinDiagnostic2389(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e);if fmt.Sprintf("%x",sha256.Sum256(raw))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{t.Fatal("owner fixture")}
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);defer func(){if s!=nil{s.Close()}}();must(s.CreateBucket("focus"));must(s.KeepVersions("focus"))
 base:=bytes.Clone(raw[:1<<20]);target:=bytes.Clone(base);for i:=4096;i<len(target);i+=4096{target[i]^=1}
 put:=func(k string,p []byte)manifestV1{o,e:=s.PutObject("focus",k,p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(o.manifestUUID,o.manifestSHA256);must(e);return m}
 first:=put("history",base);second:=put("history",target)
 _,e=s.AuthorityMigrate(AuthPolicy{Bucket:"focus",Prefix:"history",Apply:true,AllowDelta:true,MinSaving:.001,MinObject:32768,MaxDepth:1,MaxBases:1,Candidates:4,Workers:2,Order:"oldest"});must(e)
 id,child:=sha256.Sum256(base),sha256.Sum256(target);rec,e:=s.authLoad(child);must(e);if rec==nil||rec.Form!=authFormDelta||len(rec.Bases)==0{t.Fatal("actual migrated child")};if !slices.ContainsFunc(rec.Bases,func(x xdBaseRef)bool{return x.SHA==id}){t.Fatal("actual outside base identity")}
 alias:=put("alias",base);must(s.Close());s,e=OpenStore(dir);must(e)
 pol:=OptimizePolicy{AuthPolicy:AuthPolicy{Bucket:"focus",Prefix:"alias",AllowDelta:true,AllowRep:true,Candidates:4,MinObject:32768,MaxDepth:2,MaxBases:1,Workers:2,Order:"oldest"},Profile:"archive",Discovery:"region",Algorithm:"global",MaxEvals:4096,noPlanCache:true}.norm()
 g,e:=s.rgBuild(t.Context(),pol);must(e);defer g.close();must(g.generate(t.Context()));g.markSurvivors();g.partition()
 v,ok:=g.idx[id];if !ok{t.Fatal("scoped actual base missing")};nd:=g.nodes[v];if nd.extDep==0{t.Fatal("actual outside child not represented")}
 cdc:=-1;for i,o:=range nd.opts{if o.kind==rgCDC{cdc=i;break}};if cdc<0{t.Fatal("actual alternate CDC option missing")}
 ev:=newRGEval(g,g.currentSel());ev.set(v,int32(cdc));if ev.req[v]!=1||!ev.feasible(v)||ev.metaOf[v]==0{t.Fatal("expected actual req1 charged CDC",ev.req[v],ev.metaOf[v])}
 compare:=func(e *rgEval,require bool){t.Helper();beforeSel:=slices.Clone(e.sel);beforeReq:=slices.Clone(e.req);beforeRef:=slices.Clone(e.ref);meta,objective,retained,writes:=e.meta,e.objective(),e.retainedBytes(),e.writes
  stock:=e.stockState2389("native",false);got:=e.state("native",false);extra:=0
  for i,n:=range g.nodes{v:=int32(i);if e.req[v]>0&&e.opt(v).kind==rgCDC&&e.req[v]==1&&(!e.live[v]||n.extDep>0){extra++;if e.metaOf[v]!=e.opt(v).meta{t.Fatal("charged metadata doesn't match")}}}
  if require&&extra==0{t.Fatal("missing actual diagnostic difference")};if got.Pins!=stock.Pins+extra||got.CDC!=stock.CDC-extra{t.Fatal("exact pin count correction",stock.Pins,got.Pins,extra)}
  got.Pins-=extra;got.CDC+=extra;if !reflect.DeepEqual(stock,got)||!slices.Equal(e.sel,beforeSel)||!slices.Equal(e.req,beforeReq)||!slices.Equal(e.ref,beforeRef)||e.meta!=meta||e.objective()!=objective||e.retainedBytes()!=retained||e.writes!=writes{t.Fatal("report changed unrelated evaluation")}
  t.Logf("outside_depth=%d live=%t req=%d charged=%d stock_pins=%d corrected_pins=%d extra=%d",nd.extDep,e.live[v],e.req[v],e.metaOf[v],stock.Pins,stock.Pins+extra,extra)
 }
 compare(ev,true)
 // Explicit no-outside-dependency scope control is evaluation-only; original persisted records untouched.
 saved:=nd.extDep;nd.extDep=0
 control:=newRGEval(g,ev.sel);compare(control,false)
 nd.extDep=saved
 // The actual whole graph includes both migrated child and its base.
 // A survivor-shadow masks only permanent base liveness while retaining child.
 p2:=pol;p2.Prefix="history"
 gg,e:=s.rgBuild(t.Context(),p2);must(e);defer gg.close();must(gg.generate(t.Context()));gg.markSurvivors();gg.partition()
 bv,ok:=gg.idx[id];if !ok{t.Fatal("whole native base")}
 cv,ok:=gg.idx[child];if !ok{t.Fatal("whole native child")}
 bn:=gg.nodes[bv];if bn.extDep!=0{t.Fatal("expected internal dependent",bn.extDep)}
 sel:=gg.currentSel();chosen:=false
 for i,o:=range bn.opts{if o.kind==rgCDC{sel[bv]=int32(i);chosen=true;break}};if !chosen{t.Fatal("internal CDC option")}
 lm:=make([]bool,len(gg.nodes));for i,n:=range gg.nodes{lm[i]=n.live};lm[bv]=false;lm[cv]=true
 shadow:=newRGEvalLive(gg,sel,lm);if shadow.req[bv]!=1||shadow.live[bv]||shadow.metaOf[bv]==0||!slices.Contains(shadow.users[bv],cv){t.Fatal("actual sole modeled child",shadow.req[bv],shadow.metaOf[bv],shadow.users[bv])}
 old,now:=shadow.stockState2389("shadow",false),shadow.state("shadow",false);extra:=0
 for i,n:=range gg.nodes{q:=int32(i);if shadow.req[q]==1&&shadow.opt(q).kind==rgCDC&&(!shadow.live[q]||n.extDep>0){extra++}}
 if extra==0||now.Pins!=old.Pins+extra||now.CDC!=old.CDC-extra{t.Fatal("nonlive count")}
 now.Pins-=extra;now.CDC+=extra;if !reflect.DeepEqual(old,now){t.Fatal("nonlive unrelated fields")}
 t.Logf("internal shadow req=%d charged=%d extra=%d",shadow.req[bv],shadow.metaOf[bv],extra)
 for i,m:=range []manifestV1{first,second,alias}{p,e:=s.manifestBytes(m);must(e);want:=base;if i==1{want=target};if !bytes.Equal(p,want){t.Fatal("actual persisted body")}}
 vr,e:=s.Verify(true);must(e);if !vr.OK(){t.Fatal(vr.Issues)}
}
