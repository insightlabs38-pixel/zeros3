package main
import(
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "reflect"
 "testing"
 "time"
)
type prRecord2351 struct{ID [32]byte;Len,Price int64}
type prFrame2351 struct{Start,End int64;Components [][32]byte;Replay float64}
type prReceipt2351 struct{Root []byte;Basis [32]byte;Kind repKind;Records []prRecord2351;Frames []prFrame2351}
func prMake2351(c *compiledAuthCandidate)(prReceipt2351,error){
 b,e:=c.root.marshal()
 r:=prReceipt2351{Root:b,Basis:c.basis,Kind:c.kind}
 if e!=nil{return r,e}
 for _,id:=range sortedSHAKeys(c.records){d:=c.records[id];r.Records=append(r.Records,prRecord2351{id,int64(len(d)),packPriceLen(d)+packRecordBytes})}
 for _,f:=range c.frames{r.Frames=append(r.Frames,prFrame2351{f.start,f.end,f.components,f.replayUS})}
 return r,nil
}
func prGraph2351(g *rgGraph,nd *rgNode,r prReceipt2351,label string)error{
 root,e:=unmarshalRepRoot(r.Root);if e!=nil{return e}
 if root.ObjSHA!=nd.sha||root.ObjSize!=nd.size{return errRepMismatch}
 rec:=authRecord{SHA:nd.sha,Size:nd.size,Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,len(nd.sk))}
 b,e:=rec.marshal();if e!=nil{return e}
 o:=&rgOpt{kind:rgRep,label:label,meta:g.roundMeta(int64(len(b))),rep:&authRepCand{kind:r.Kind,root:root}}
 o.write=o.meta
 var prev [32]byte
 for i,row:=range r.Records{
  if row.Len<=0||row.Price<0||i>0&&bytes.Compare(prev[:],row.ID[:])>=0{return errRepMismatch};prev=row.ID
  component,known:=g.cid[row.ID];if !known{component=g.comp(row.ID,row.Len,row.Price)}
  o.comps=append(o.comps,component)
  if n,e:=g.s.casStat(row.ID);e!=nil||n!=row.Len{o.write+=g.cphys[component]}
 }
 frames:=make([]compiledAuthFrame,0,len(r.Frames));for _,f:=range r.Frames{frames=append(frames,compiledAuthFrame{f.Start,f.End,f.Components,f.Replay})}
 if e=g.layoutCompiled(o,root.Rep,frames);e!=nil{return e}
 nd.opts=append(nd.opts,o);return nil
}
func TestBacklogNativeCompiledNomination2351(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 dir:=t.TempDir();s,e:=OpenStore(dir);must(e);must(s.CreateBucket("source"))
 gz:=func(p []byte,level int)[]byte{var b bytes.Buffer;w,e:=gzip.NewWriterLevel(&b,level);must(e);_,e=w.Write(p);must(e);must(w.Close());return b.Bytes()}
 put:=func(k string,p []byte)manifestV1{en,e:=s.PutObject("source",k,p,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e);return m}
 type job struct{bm,tm manifestV1;mode string;body []byte}
 var jobs []job
 for i:=range 3{
  p:=bytes.Clone(raw[i*117903:i*117903+(128<<10)]);q:=bytes.Clone(p);for at:=i*91;at<len(q);at+=4096{q[at]^=1}
  a,b:=gz(p,1),gz(q,6)
  rb,rt:=put(fmt.Sprintf("base-%d",i),p),put(fmt.Sprintf("target-%d",i),q)
  cb,ct:=put(fmt.Sprintf("gzip-base-%d",i),a),put(fmt.Sprintf("gzip-target-%d",i),b)
  jobs=append(jobs,job{rb,rt,"bitpatch",q},job{cb,ct,"distance-corrected",b},job{cb,ct,"relative",b})
 }
 compile:=func(j job)*compiledAuthCandidate{
  a,e:=s.manifestBytes(j.bm);must(e);b,e:=s.manifestBytes(j.tm);must(e)
  if !bytes.Equal(j.body,b){t.Fatal("fresh native source")}
  c,e:=prepareCompiledAuthority(t.Context(),j.bm,j.tm,a,b,j.mode);must(e)
  return c
 }
 checks:=func(c *compiledAuthCandidate,r prReceipt2351){
  for _,pol:=range []OptimizePolicy{{},{JointPlacement:true},{PriceCurrentStorage:true},{JointPlacement:true,PriceCurrentStorage:true}}{
   a,b:=&rgGraph{s:s,pol:pol,block:4096,cid:map[[32]byte]int32{}},&rgGraph{s:s,pol:pol,block:4096,cid:map[[32]byte]int32{}}
   x,y:=&rgNode{sha:c.root.ObjSHA,size:c.root.ObjSize,sk:[]uint64{1,2}},&rgNode{sha:c.root.ObjSHA,size:c.root.ObjSize,sk:[]uint64{1,2}}
   must(a.addCompiledOpt(x,c,"actual"));must(prGraph2351(b,y,r,"actual"))
   xo,yo:=x.opts[0],y.opts[0]
   xb,e:=xo.rep.root.marshal();must(e);yb,e:=yo.rep.root.marshal();must(e);if !bytes.Equal(xb,yb){t.Fatal("root canonical bytes")};xo.rep.root=yo.rep.root;xo.compiled=nil
   if !reflect.DeepEqual(xo,yo){t.Fatal("option geometry")}
   if !reflect.DeepEqual(a.csha,b.csha)||!reflect.DeepEqual(a.cphys,b.cphys)||!reflect.DeepEqual(a.clen,b.clen)||!reflect.DeepEqual(a.craw,b.craw)||!reflect.DeepEqual(a.cpend,b.cpend)||!reflect.DeepEqual(a.cpacked,b.cpacked)||!reflect.DeepEqual(a.cprice,b.cprice)||!reflect.DeepEqual(a.ext,b.ext){t.Fatal("dynamic graph accounting")}
  }
 }
 key:=func(pc *rgPlanCache,j job)[32]byte{a,e:=json.Marshal(j.bm);must(e);b,e:=json.Marshal(j.tm);must(e);return pc.key('V',[]byte("nomination-only-study2351"),a,b,[]byte(j.mode))}
 pc:=s.newPlanCache(OptimizePolicy{CompiledTransforms:true});if pc==nil{t.Fatal("cache")}
 for i,j:=range jobs{
  start:=time.Now();c:=compile(j);r,e:=prMake2351(c);must(e);checks(c,r)
  b,e:=json.Marshal(r);must(e);var body int;for _,p:=range c.records{body+=len(p)}
  pc.put('V',key(pc,j),b)
  t.Logf("job=%d mode=%s receipt_bytes=%d candidate_record_bytes=%d compile_and_graph=%s",i,j.mode,len(b),body,time.Since(start))
 }
 pc.finish(false);t.Logf("cache_alloc=%d cache_files=%d",pc.st.Bytes,pc.st.Files);must(s.Close())
 s,e=OpenStore(dir);must(e);defer s.Close()
 pc=s.newPlanCache(OptimizePolicy{CompiledTransforms:true})
 for i,j:=range jobs{
  start:=time.Now();b:=pc.get('V',key(pc,j));if b==nil{t.Fatal("reopened cache miss")}
  var r prReceipt2351;must(json.Unmarshal(b,&r))
  nd:=&rgNode{sha:sha256.Sum256(j.body),size:int64(len(j.body)),sk:[]uint64{1,2}}
  g:=&rgGraph{s:s,block:4096,cid:map[[32]byte]int32{}}
  must(prGraph2351(g,nd,r,"actual"));lookup:=time.Since(start);before:=nd.opts[0].write
  // Fresh verified native source/target is mandatory for any selected receipt.
  t0:=time.Now();c:=compile(j);fresh,e:=prMake2351(c);must(e)
  if !reflect.DeepEqual(r,fresh){t.Fatal("selected receipt does not match fresh")}
  altered:=r;altered.Records=append([]prRecord2351(nil),r.Records...);altered.Records[0].Price++
  if reflect.DeepEqual(altered,fresh){t.Fatal("changed receipt accepted")}
  checks(c,r);must(s.stageCompiledAuthority(t.Context(),c,0));checks(c,r)
  // Read the actual staged native closure without any cached record data.
  native:=s.newRepSource(c.root.Descs,nil);env:=&repEnv{Src:native,Limits:repProdLimits}
  n,h,e:=env.reconstruct(c.root.Rep,io.Discard);must(e);native.close()
  if n!=c.root.ObjSize||h!=c.root.ObjSHA{t.Fatal("native staged proof")}
  nd=&rgNode{sha:c.root.ObjSHA,size:c.root.ObjSize,sk:[]uint64{1,2}}
  g=&rgGraph{s:s,block:4096,cid:map[[32]byte]int32{}}
  must(prGraph2351(g,nd,r,"actual"));after:=nd.opts[0].write
  if after>before{t.Fatal("dynamic cost grew after stage")}
  t.Logf("reopen_job=%d lookup_graph=%s fresh_recompile_stage_proof=%s modeled_write_before=%d after=%d",i,lookup,time.Since(t0),before,after)
 }
 pc.finish(false);v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
