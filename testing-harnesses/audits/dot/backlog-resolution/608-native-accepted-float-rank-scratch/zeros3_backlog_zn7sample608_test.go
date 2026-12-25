package main
import("bytes";"context";"crypto/sha256";"fmt";"os";"path/filepath";"runtime";"syscall";"sync/atomic";"testing";"time")
type bit608obj struct{name string;raw []byte;lay *ncNumcoreLayout;man manifestV1;sha [32]byte}
type bit608resolve struct{by map[ncNumcoreID]ncNumcoreStored}
func(r bit608resolve)Open(ctx context.Context,id ncNumcoreID)(ncNumcoreStored,error){if x,ok:=r.by[id];ok{return x,nil};return ncNumcoreStored{},ncNumcoreErrMissing7}
func(r bit608resolve)Aux(ctx context.Context,id ncNumcoreID)([]byte,error){return nil,ncNumcoreErrMissing7}
func cpu608()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
type countRead608 struct {r *authObjAt;calls,bytes atomic.Int64}
func(r *countRead608)ReadAt(p []byte,off int64)(int,error){n,e:=r.r.ReadAt(p,off);r.calls.Add(1);r.bytes.Add(int64(len(p)));return n,e}
func TestBacklogZN7Sample608(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 paths:=[]string{"/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-qwen572/instruct-subset.safetensors","/tmp/zs-coder584/coder-base-subset.safetensors","/tmp/zs-coder584/coder-instruct-subset.safetensors"}
 var objects []bit608obj
 for i,p:=range paths{raw,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};lay,e:=authZN7Layout(bytes.NewReader(raw),int64(len(raw)));if e!=nil{t.Fatal(e)}
 name:=fmt.Sprintf("model-%d",i);done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(raw),true,ingestOptions{size:int64(len(raw)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",name,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
 ent,e:=s.lookupObject("b",name);if e!=nil{t.Fatal(e)};m,e:=s.readVerifiedManifest(ent.manifestUUID,ent.manifestSHA256);if e!=nil{t.Fatal(e)}
 objects=append(objects,bit608obj{filepath.Base(p),raw,lay,m,sha256.Sum256(raw)})
 }
 if _,e=s.placeAuthorityArchive(t.Context(),0,false,0,archiveMinBenefit,0);e!=nil{t.Fatal(e)}
 for _,target:=range []int{1,3}{t.Run(objects[target].name,func(t *testing.T){
 x:=objects[target];var cand []int;for i:=range objects{if i!=target{cand=append(cand,i)}}
 matched:=make([][]int,len(cand))
 for j,idx:=range cand{b:=objects[idx];by:=map[string]int{};for i,v:=range b.lay.T{by[v.Name]=i}
  matched[j]=make([]int,len(x.lay.T));for i,a:=range x.lay.T{k,ok:=by[a.Name];if !ok{t.Fatal("expected shape match")};v:=b.lay.T[k];if a.Len!=v.Len||a.Cols!=v.Cols||a.DT!=v.DT{t.Fatal("expected same layout")};matched[j][i]=k}
 }
 type arm608 struct{name string;use bool}
 var golden [32]byte;var callsGolden,bytesGolden int64
 arms:=[]arm608{{"candidate-a",true},{"candidate-b",true}}
 for _,a:=range arms{
  ids:=[]int{0,1,2}
  tr:=s.newAuthObjAt(x.man);tc:=&countRead608{r:tr};var counters []*countRead608;var srcs []*authObjAt;var bins []ncNumcoreBaseIn
  for _,slot:=range ids{b:=objects[cand[slot]];ra:=s.newAuthObjAt(b.man);srcs=append(srcs,ra);counter:=&countRead608{r:ra};counters=append(counters,counter);bins=append(bins,ncNumcoreBaseIn{ID:ncNumcoreID(b.sha),Len:int64(len(b.raw)),Src:ncNumcoreRawSource{R:counter,L:b.lay}})}
  cands:=func(i int)[]ncNumcoreCand{var out []ncNumcoreCand;for j,slot:=range ids{out=append(out,ncNumcoreCand{Slot:j,TIdx:matched[slot][i]})};return out}
  runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);at,cpu:=time.Now(),cpu608();var out bytes.Buffer
  st,e:=ncNumcoreEncode(t.Context(),&out,tc,x.lay,bins,cands,nil,ncNumcoreEncOpts{Workers:1})
  wall,spent:=time.Since(at),cpu608()-cpu;runtime.ReadMemStats(&m1);tr.close();for _,r:=range srcs{r.close()};if e!=nil{t.Fatal("native encoder",e)}
  sum:=sha256.Sum256(out.Bytes());calls,requested:=tc.calls.Load(),tc.bytes.Load();for _,r:=range counters{calls+=r.calls.Load();requested+=r.bytes.Load()}
  if golden==([32]byte{}){golden=sum;callsGolden=calls;bytesGolden=requested;want:=map[int]string{1:"3e0ba951c2c9674f41a57fb7a88b107d89ff8e704b060481d00b64793e4026aa",3:"dc4a710a468cc754648a9460fc7c91688397fdcc5d702d72a9ec0fa3a2a2cedf"}[target];if fmt.Sprintf("%x",sum)!=want||calls!=map[int]int64{1:2264,3:2158}[target]||requested!=map[int]int64{1:27330400,3:13797216}[target]{t.Fatal("prior exact stock result differs",sum,calls,requested)}}else if sum!=golden||calls!=callsGolden||requested!=bytesGolden{t.Fatal("exact native bytes / physical source request geometry")}
  obj,e:=ncNumcoreOpenObject(bytes.NewReader(out.Bytes()),int64(out.Len()));if e!=nil{t.Fatal(e)}
  resolver:=bit608resolve{by:map[ncNumcoreID]ncNumcoreStored{}};var decsrc []*authObjAt;for _,slot:=range ids{b:=objects[cand[slot]];ra:=s.newAuthObjAt(b.man);decsrc=append(decsrc,ra);resolver.by[ncNumcoreID(b.sha)]=ncNumcoreStored{Raw:ra,Lay:b.lay}}
  h:=sha256.New();_,e=obj.DecodeTo(t.Context(),h,resolver,ncNumcoreDecOpts{Workers:1});if e!=nil||!bytes.Equal(h.Sum(nil),x.sha[:]){t.Fatal("actual native whole",e)}
  for i:=0;i<16;i++{off:=int64(i*131071+97)%(int64(len(x.raw))-4096);got,_,e:=obj.ReadRange(t.Context(),off,4096,resolver,ncNumcoreDecOpts{Workers:1});if e!=nil||!bytes.Equal(got,x.raw[off:off+4096]){t.Fatal("exact range",e)}}
  for _,r:=range decsrc{r.close()}
  t.Logf("arm=%s serialized=%d sha=%x candidates=%d sampled_eval=%d full_eval=%d picks=%v base_slots=%v source_calls=%d source_requested=%d allocation=%d cpu=%s wall=%s",a.name,out.Len(),sha256.Sum256(out.Bytes()),len(bins),st.CandEvals,st.FullEvals,st.Picks,st.BaseSlots,calls,requested,m1.TotalAlloc-m0.TotalAlloc,spent,wall)
 }
 })}
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native deep source",e,vr.Issues)}
}
