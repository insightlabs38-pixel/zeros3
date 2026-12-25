package main
import("bytes";"context";"crypto/sha256";"fmt";"io";"os";"runtime";"syscall";"testing";"time")
var nativeSampleReuse598 bool
type rank602reader struct{r io.ReaderAt;calls,total int64}
func(r *rank602reader)ReadAt(p []byte,off int64)(int,error){r.calls++;r.total+=int64(len(p));return r.r.ReadAt(p,off)}
type rank602obj struct{raw []byte;lay *ncNumcoreLayout;sha [32]byte}
func cpu602()time.Duration{var r syscall.Rusage;syscall.Getrusage(syscall.RUSAGE_SELF,&r);return time.Duration(r.Utime.Nano()+r.Stime.Nano())}
func TestBacklogZN7Rank602(t *testing.T){
 paths:=[]string{"/tmp/zs-qwen572/base-subset.safetensors","/tmp/zs-qwen572/instruct-subset.safetensors","/tmp/zs-coder584/coder-base-subset.safetensors","/tmp/zs-coder584/coder-instruct-subset.safetensors"}
 var objs []rank602obj
 for _,path:=range paths{raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};lay,e:=authZN7Layout(bytes.NewReader(raw),int64(len(raw)));if e!=nil{t.Fatal(e)};objs=append(objs,rank602obj{raw,lay,sha256.Sum256(raw)})}
 for _,ti:=range []int{1,3}{for _,perm:=range []bool{false,true}{t.Run(fmt.Sprintf("target%d-perm%v",ti,perm),func(t *testing.T){
 x:=objs[ti];var ids []int;for i:=range objs{if i!=ti{ids=append(ids,i)}}
 var match [][]int
 for _,i:=range ids{b:=objs[i];by:=map[string]int{};for j,v:=range b.lay.T{by[v.Name]=j};var list []int;for _,v:=range x.lay.T{j,ok:=by[v.Name];if !ok{t.Fatal("missing")};u:=b.lay.T[j];if v.DT!=u.DT||v.Len!=u.Len||v.Cols!=u.Cols{t.Fatal("shape")};list=append(list,j)};match=append(match,list)}
 var gold string;var goldCalls,goldBytes int64
 for round:=0;round<3;round++{for j:=0;j<2;j++{
 arm:=(round+j)%2;nativeSampleReuse598=arm==1;var readers []*rank602reader;var bases []ncNumcoreBaseIn
 tr:=&rank602reader{r:bytes.NewReader(x.raw)}
 for _,i:=range ids{b:=objs[i];r:=&rank602reader{r:bytes.NewReader(b.raw)};readers=append(readers,r);bases=append(bases,ncNumcoreBaseIn{ID:ncNumcoreID(b.sha),Len:int64(len(b.raw)),Src:ncNumcoreRawSource{R:r,L:b.lay}})}
 cands:=func(i int)[]ncNumcoreCand{var out []ncNumcoreCand;for slot:=range ids{c:=ncNumcoreCand{Slot:slot,TIdx:match[slot][i]};v:=x.lay.T[i];if perm&&slot==0&&v.Cols>0&&v.Len/int64(v.DT.Width())%v.Cols==0{c.Perm=ncNumcorePermHint{Kind:1,Heads:1}};out=append(out,c)};return out}
 runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);cpu,start:=cpu602(),time.Now();var current string
 for rep:=0;rep<24;rep++{
 st:=&ncNumcoreEncStats{Picks:make([]int,len(x.lay.T))};e:=ncNumcore_encoder{ctx:context.Background(),tgt:tr,lay:x.lay,bases:bases,cands:cands,o:ncNumcoreEncOpts{Window:1<<16,SampleEl:8192},st:st}
 var signature string
 for i:=range x.lay.T{v:=&x.lay.T[i];if !v.DT.IsFloat(){continue};p,err:=e.planFloat(i,v);if err!=nil{t.Fatal(err)};signature+=fmt.Sprintf("%d:%d:%d:%v;",i,p.win,p.depth,p.ref)}
 signature+=fmt.Sprint(st.Picks,st.CandEvals,st.FullEvals);if rep==0{current=signature}else if current!=signature{t.Fatal("rank repeat")}
 }
 runtime.ReadMemStats(&b);calls,total:=tr.calls,tr.total;for _,r:=range readers{calls+=r.calls;total+=r.total}
 if round==0&&j==0{gold=current;goldCalls=calls;goldBytes=total}else if current!=gold||calls!=goldCalls||total!=goldBytes{t.Fatal("rank or request sequence geometry changed")}
 t.Logf("target=%d perm=%v arm=%d round=%d allocation=%d allocs=%d calls=%d bytes=%d cpu=%s wall=%s plan_sha=%x",ti,perm,arm,round,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,calls,total,cpu602()-cpu,time.Since(start),sha256.Sum256([]byte(current)))
 }}
 })}}
 nativeSampleReuse598=false
}
