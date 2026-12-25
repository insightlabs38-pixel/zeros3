package main
import("bytes";"context";"crypto/sha256";"encoding/binary";"fmt";"io";"os";"runtime";"syscall";"testing";"time")
type rank608reader struct{r io.ReaderAt;calls,total int64}
func(r *rank608reader)ReadAt(p []byte,off int64)(int,error){r.calls++;r.total+=int64(len(p));return r.r.ReadAt(p,off)}
type rank608obj struct{raw []byte;lay *ncNumcoreLayout;sha [32]byte}
func rankCPU608()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestBacklogZN7Rank608(t *testing.T){
 paths:=[]string{"/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-qwen572/instruct-subset.safetensors","/tmp/zs-coder584/coder-base-subset.safetensors","/tmp/zs-coder584/coder-instruct-subset.safetensors"}
 var objs []rank608obj
 for _,path:=range paths{raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};lay,e:=authZN7Layout(bytes.NewReader(raw),int64(len(raw)));if e!=nil{t.Fatal(e)};objs=append(objs,rank608obj{raw,lay,sha256.Sum256(raw)})}
 for _,ti:=range []int{1,3}{for _,perm:=range []bool{false,true}{t.Run(fmt.Sprintf("target%d-perm%v",ti,perm),func(t *testing.T){
 x:=objs[ti];var ids []int;for i:=range objs{if i!=ti{ids=append(ids,i)}}
 var match [][]int
 for _,i:=range ids{b:=objs[i];by:=map[string]int{};for j,v:=range b.lay.T{by[v.Name]=j};var list []int;for _,v:=range x.lay.T{j,ok:=by[v.Name];if !ok{t.Fatal("missing")};u:=b.lay.T[j];if v.DT!=u.DT||v.Len!=u.Len||v.Cols!=u.Cols{t.Fatal("shape")};list=append(list,j)};match=append(match,list)}
 var gold string;var goldCalls,goldBytes int64
 for round:=0;round<3;round++{for j:=0;j<2;j++{
 arm:=(round+j)%2;var readers []*rank608reader;var bases []ncNumcoreBaseIn
 tr:=&rank608reader{r:bytes.NewReader(x.raw)}
 for _,i:=range ids{b:=objs[i];r:=&rank608reader{r:bytes.NewReader(b.raw)};readers=append(readers,r);bases=append(bases,ncNumcoreBaseIn{ID:ncNumcoreID(b.sha),Len:int64(len(b.raw)),Src:ncNumcoreRawSource{R:r,L:b.lay}})}
 cands:=func(i int)[]ncNumcoreCand{var out []ncNumcoreCand;for slot:=range ids{c:=ncNumcoreCand{Slot:slot,TIdx:match[slot][i]};v:=x.lay.T[i];if perm&&slot==0&&v.Cols>0&&v.Len/int64(v.DT.Width())%v.Cols==0{c.Perm=ncNumcorePermHint{Kind:1,Heads:1}};out=append(out,c)};return out}
 runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=rankCPU608(),time.Now();var current string
 for rep:=0;rep<24;rep++{
 st:=&ncNumcoreEncStats{Picks:make([]int,len(x.lay.T))};e:=ncNumcore_encoder{ctx:context.Background(),tgt:tr,lay:x.lay,bases:bases,cands:cands,o:ncNumcoreEncOpts{Window:1<<16,SampleEl:8192},st:st}
 var signature string
 for i:=range x.lay.T{v:=&x.lay.T[i];if !v.DT.IsFloat(){continue};p,err:=e.planFloat(i,v);if err!=nil{t.Fatal(err)};signature+=fmt.Sprintf("%d:%d:%d:%v;",i,p.win,p.depth,p.ref)}
 signature+=fmt.Sprint(st.Picks,st.CandEvals,st.FullEvals);if rep==0{current=signature}else if current!=signature{t.Fatal("rank repeat")}
 }
 runtime.ReadMemStats(&b);calls,total:=tr.calls,tr.total;for _,r:=range readers{calls+=r.calls;total+=r.total}
 if round==0&&j==0{gold=current;goldCalls=calls;goldBytes=total;want:="88741e46829785a570037a35b3e38071de3313ed362122b4c1a72da7db367fe6";if ti==1{want="c91ea2ffa31a962a85582c9ecc4264cfdd25d7351c9afd5e5bac85692bb5507b";if perm{want="ae1d360867604a220fa8959c62dc9b4588b8255f91c9f60d467d57d2dab3dfa8"}};wc,wb:=int64(49152),int64(6291456);if perm{wc,wb=2688,5578752};if fmt.Sprintf("%x",sha256.Sum256([]byte(current)))!=want||calls!=wc||total!=wb{t.Fatal("prior stock rank/geometry differs")}}else if current!=gold||calls!=goldCalls||total!=goldBytes{t.Fatal("rank or request sequence geometry changed")}
 t.Logf("target=%d perm=%v arm=%d round=%d allocation=%d allocs=%d calls=%d bytes=%d cpu=%s wall=%s plan_sha=%x",ti,perm,arm,round,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,calls,total,rankCPU608()-cpu,time.Since(start),sha256.Sum256([]byte(current)))
 }}
 })}}
 
}

// Controlled cross-type and nonraw positive fallbacks on exact real model elements.
type nonRaw608 struct{ncNumcoreSource}
func TestBacklogZN7Fallback608(t *testing.T){
 raw,e:=os.ReadFile("/tmp/zs-qwen572/base-subset.safetensors");if e!=nil{t.Fatal(e)}
 other,e:=os.ReadFile("/tmp/zs-qwen572/instruct-subset.safetensors");if e!=nil{t.Fatal(e)}
 l,e:=authZN7Layout(bytes.NewReader(raw),int64(len(raw)));if e!=nil{t.Fatal(e)};ol,e:=authZN7Layout(bytes.NewReader(other),int64(len(other)));if e!=nil{t.Fatal(e)}
 var a,b []byte;for i,v:=range l.T{if v.DT==ncNumcoreDBF16&&v.Len>=8192&&ol.T[i].Name==v.Name&&ol.T[i].DT==v.DT&&ol.T[i].Len>=8192{a=raw[v.Off:v.Off+8192];b=other[ol.T[i].Off:ol.T[i].Off+8192];break}}
 if a==nil{t.Fatal("expected actual BF16 source")}
 f32:=make([]byte,16384);for i:=0;i<4096;i++{v:=binary.LittleEndian.Uint16(a[i*2:]);binary.LittleEndian.PutUint32(f32[i*4:],uint32(v)<<16)}
 mk:=func(raw []byte,dt ncNumcoreDType)(*ncNumcoreLayout,ncNumcoreRawSource){l:=&ncNumcoreLayout{Size:int64(len(raw)),T:[]ncNumcoreTensor{{Name:"tensor",DT:dt,Len:int64(len(raw)),Cols:64}}};return l,ncNumcoreRawSource{R:bytes.NewReader(raw),L:l}}
 tl,ts:=mk(a,ncNumcoreDBF16);_,fs:=mk(f32,ncNumcoreDF32);_,bs:=mk(b,ncNumcoreDBF16)
 bases:=[]ncNumcoreBaseIn{{Src:fs},{Src:bs},{Src:nonRaw608{bs}},{Src:nonRaw608{ts}}}
 st:=&ncNumcoreEncStats{Picks:make([]int,1)}
 enc:=ncNumcore_encoder{ctx:context.Background(),tgt:ts.R,lay:tl,bases:bases,cands:func(int)[]ncNumcoreCand{return []ncNumcoreCand{{Slot:0},{Slot:1},{Slot:2},{Slot:3}}},o:ncNumcoreEncOpts{Window:1<<16,SampleEl:8192},st:st}
 plan,e:=enc.planFloat(0,&tl.T[0]);if e!=nil||plan.ref==nil||plan.ref.Slot!=0||st.Picks[0]!=0||st.CandEvals!=7||st.FullEvals!=0{t.Fatal("positive cross-type / nonraw two-stage rank",e,plan,st)}
 ref:=&ncNumcoreRef{TIdx:0};old,e:=ncNumcore_readRef(context.Background(),fs,ref,0,4096,ncNumcoreDBF16,false);if e!=nil{t.Fatal(e)};into,e:=ncNumcore_readRefInto(context.Background(),fs,ref,0,4096,ncNumcoreDBF16,false,make([]byte,len(f32)));if e!=nil||old.DT!=into.DT||!bytes.Equal(old.Data,into.Data){t.Fatal("exact caller-owned positive F32 reference",e)}
 pred,e:=ncNumcore_predWindow(nil,ncNumcoreDBF16,into,0,4096,64);if e!=nil||!bytes.Equal(pred,a){t.Fatal("exact real BF16 words after conversion",e)}
}
