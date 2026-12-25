package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"math/bits";"os";"path/filepath";"runtime";"slices";"syscall";"testing";"time")
type bit584obj struct{name string;raw []byte;lay *ncNumcoreLayout;man manifestV1;sha [32]byte}
type bit584resolve struct{by map[ncNumcoreID]ncNumcoreStored}
func(r bit584resolve)Open(ctx context.Context,id ncNumcoreID)(ncNumcoreStored,error){if x,ok:=r.by[id];ok{return x,nil};return ncNumcoreStored{},ncNumcoreErrMissing7}
func(r bit584resolve)Aux(ctx context.Context,id ncNumcoreID)([]byte,error){return nil,ncNumcoreErrMissing7}
func cpu584()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func diff584(a,b []byte)uint64{var s uint64;for i:=0;i+1<len(a);i+=2{s+=uint64(bits.OnesCount16(binary.LittleEndian.Uint16(a[i:])^binary.LittleEndian.Uint16(b[i:])))};return s}
func TestBacklogBitDistance584(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 paths:=[]string{"/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-qwen572/instruct-subset.safetensors","/tmp/zs-coder584/coder-base-subset.safetensors","/tmp/zs-coder584/coder-instruct-subset.safetensors"}
 var objects []bit584obj
 for i,p:=range paths{raw,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};lay,e:=authZN7Layout(bytes.NewReader(raw),int64(len(raw)));if e!=nil{t.Fatal(e)}
 name:=fmt.Sprintf("model-%d",i);done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(raw),true,ingestOptions{size:int64(len(raw)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",name,ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
 ent,e:=s.lookupObject("b",name);if e!=nil{t.Fatal(e)};m,e:=s.readVerifiedManifest(ent.manifestUUID,ent.manifestSHA256);if e!=nil{t.Fatal(e)}
 objects=append(objects,bit584obj{filepath.Base(p),raw,lay,m,sha256.Sum256(raw)})
 }
 if _,e=s.placeAuthorityArchive(t.Context(),0,false,0,archiveMinBenefit,0);e!=nil{t.Fatal(e)}
 for _,target:=range []int{1,3}{t.Run(objects[target].name,func(t *testing.T){
 x:=objects[target];var cand []int;for i:=range objects{if i!=target{cand=append(cand,i)}}
 matched:=make([][]int,len(cand));sampled:=make([][]float64,len(cand));var total []float64;var oracle []float64
 start,cpu:=time.Now(),cpu584();var requested int64;var sampleCPU,sampleWall,oracleCPU,oracleWall time.Duration
 for j,idx:=range cand{
  b:=objects[idx];by:=map[string]int{};for i,v:=range b.lay.T{by[v.Name]=i};matched[j]=make([]int,len(x.lay.T));sampled[j]=make([]float64,len(x.lay.T))
  tr,br:=s.newAuthObjAt(x.man),s.newAuthObjAt(b.man)
  targetBuf,baseBuf:=make([]byte,4096),make([]byte,4096);var ts,tn,fs,fn uint64;var weighted float64;var weight int64
  for i,a:=range x.lay.T{k,ok:=by[a.Name];if !ok{t.Fatal("expected shape match",a.Name)};v:=b.lay.T[k];if a.Len!=v.Len||a.Cols!=v.Cols||a.DT!=v.DT||a.Len<4096{t.Fatal("expected identical BF16 tensor shape")};matched[j][i]=k
    sat,scpu:=time.Now(),cpu584();var bitsum,words uint64;for k:=0;k<8;k++{off:=(int64(k)*(a.Len-4096)/7)&^1;_,e=io.ReadFull(io.NewSectionReader(tr,a.Off+off,4096),targetBuf);if e!=nil{t.Fatal(e)};_,e=io.ReadFull(io.NewSectionReader(br,v.Off+off,4096),baseBuf);if e!=nil{t.Fatal(e)};requested+=8192;bitsum+=diff584(targetBuf,baseBuf);words+=2048}
    sampleCPU+=cpu584()-scpu;sampleWall+=time.Since(sat);sampled[j][i]=float64(bitsum)/float64(words);ts+=bitsum;tn+=words;weighted+=sampled[j][i]*float64(a.Len/2);weight+=a.Len/2
    oat,ocpu:=time.Now(),cpu584();nbits:=diff584(x.raw[a.Off:a.Off+a.Len],b.raw[v.Off:v.Off+v.Len]);oracleCPU+=cpu584()-ocpu;oracleWall+=time.Since(oat);nwords:=uint64(a.Len/2);fs+=nbits;fn+=nwords;t.Logf("tensor=%s candidate=%s sampled_bits=%.5f full_bits=%.5f",a.Name,b.name,sampled[j][i],float64(nbits)/float64(nwords))
  }
  tr.close();br.close();t.Logf("candidate=%s equal_tensor_sample=%.5f weighted_sample=%.5f",b.name,float64(ts)/float64(tn),weighted/float64(weight));total=append(total,weighted/float64(weight));oracle=append(oracle,float64(fs)/float64(fn))
 }
 t.Logf("rank_target=%s candidate_names=%v sampled_avg=%v full_avg=%v sample_requested=%d sample_cpu=%s sample_wall=%s resident_full_oracle_cpu=%s resident_full_oracle_wall=%s combined_measure_cpu=%s combined_wall=%s",x.name,[]string{objects[cand[0]].name,objects[cand[1]].name,objects[cand[2]].name},total,oracle,requested,sampleCPU,sampleWall,oracleCPU,oracleWall,cpu584()-cpu,time.Since(start))
 t.Logf("sampled_model_top1=%s",objects[cand[slices.Index(total,slices.Min(total))]].name)
 type arm584 struct{name string;pick int;perTensor,exhaustive bool}
 arms:=[]arm584{{"native-all3", -1,false,false},{"native-exhaustive3",-1,false,true},{"sampled-per-tensor-top1",-1,true,false}}
 for j:=range cand{arms=append(arms,arm584{fmt.Sprintf("single-%s",objects[cand[j]].name),j,false,false})}
 for _,a:=range arms{
  ids:=[]int{0,1,2};if a.pick>=0{ids=[]int{a.pick}}
  tr:=s.newAuthObjAt(x.man);var srcs []*authObjAt;var bins []ncNumcoreBaseIn
  for _,slot:=range ids{b:=objects[cand[slot]];ra:=s.newAuthObjAt(b.man);srcs=append(srcs,ra);bins=append(bins,ncNumcoreBaseIn{ID:ncNumcoreID(b.sha),Len:int64(len(b.raw)),Src:ncNumcoreRawSource{R:ra,L:b.lay}})}
  cands:=func(i int)[]ncNumcoreCand{var out []ncNumcoreCand;if a.perTensor{best:=0;for k:=1;k<len(ids);k++{if sampled[ids[k]][i]<sampled[ids[best]][i]{best=k}};return []ncNumcoreCand{{Slot:best,TIdx:matched[ids[best]][i]}}};for j,slot:=range ids{out=append(out,ncNumcoreCand{Slot:j,TIdx:matched[slot][i]})};return out}
  runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);at,cpu:=time.Now(),cpu584();var out bytes.Buffer
  st,e:=ncNumcoreEncode(t.Context(),&out,tr,x.lay,bins,cands,nil,ncNumcoreEncOpts{Workers:1,Exhaustive:a.exhaustive})
  wall,spent:=time.Since(at),cpu584()-cpu;runtime.ReadMemStats(&m1);tr.close();for _,r:=range srcs{r.close()};if e!=nil{t.Fatal("native encoder",e)}
  obj,e:=ncNumcoreOpenObject(bytes.NewReader(out.Bytes()),int64(out.Len()));if e!=nil{t.Fatal(e)}
  resolver:=bit584resolve{by:map[ncNumcoreID]ncNumcoreStored{}};var decsrc []*authObjAt;for _,slot:=range ids{b:=objects[cand[slot]];ra:=s.newAuthObjAt(b.man);decsrc=append(decsrc,ra);resolver.by[ncNumcoreID(b.sha)]=ncNumcoreStored{Raw:ra,Lay:b.lay}}
  h:=sha256.New();_,e=obj.DecodeTo(t.Context(),h,resolver,ncNumcoreDecOpts{Workers:1});if e!=nil||!bytes.Equal(h.Sum(nil),x.sha[:]){t.Fatal("actual native whole",e)}
  for i:=0;i<16;i++{off:=int64(i*131071+97)%(int64(len(x.raw))-4096);got,_,e:=obj.ReadRange(t.Context(),off,4096,resolver,ncNumcoreDecOpts{Workers:1});if e!=nil||!bytes.Equal(got,x.raw[off:off+4096]){t.Fatal("exact range",e)}}
  for _,r:=range decsrc{r.close()}
  t.Logf("arm=%s serialized=%d sha=%x candidates=%d sampled_eval=%d full_eval=%d picks=%v base_slots=%v allocation=%d cpu=%s wall=%s",a.name,out.Len(),sha256.Sum256(out.Bytes()),len(bins),st.CandEvals,st.FullEvals,st.Picks,st.BaseSlots,m1.TotalAlloc-m0.TotalAlloc,spent,wall)
 }
 })}
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native deep source",e,vr.Issues)}
}
