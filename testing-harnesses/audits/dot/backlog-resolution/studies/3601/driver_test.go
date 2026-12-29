package main
import("bytes";"crypto/sha256";"fmt";"io";"os";"runtime";"testing";"time";"reflect")
type narMetaCount3600 struct{r io.ReaderAt;bytes,calls int64}
func(r *narMetaCount3600)ReadAt(p []byte,o int64)(int,error){n,e:=r.r.ReadAt(p,o);r.bytes+=int64(n);r.calls++;return n,e}
type narMetaReject3600 struct{r io.ReaderAt;lo,hi int64}
func(r narMetaReject3600)ReadAt(p []byte,o int64)(int,error){if o<r.hi&&o+int64(len(p))>r.lo{return 0,fmt.Errorf("independent unavailable payload interval")};return r.r.ReadAt(p,o)}
func TestNARMetadataSmallWindows3601(t *testing.T){
 base:="/workspace/scratch/59970b1bf780/zs-nar3543/"
 for _,tag:=range []string{"original","holdout","listing3588-fixtures/valid"}{
  f,e:=os.Open(base+tag+".nar");if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)}
  ref,e:=OpenNAR(f,st.Size(),0,0);if e!=nil{t.Fatal(e)}
  type stats struct{Reads,Calls int64;Alloc uint64;Wall time.Duration}
  all:=map[int][]stats{}
  for round:=0;round<4;round++{
   order:=[]int{0,128,256,512,1024,2048,4096};if round%2==1{order=[]int{4096,2048,1024,512,256,128,0}}
   for _,size:=range order{
    runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);rr:=&narMetaCount3600{r:f};var input io.ReaderAt=rr
    if size!=0{input=&narMetaWindow3600{r:rr,base:0,end:st.Size(),buf:make([]byte,size)}}
    start:=time.Now();v,e:=OpenNAR(input,st.Size(),0,0);dur:=time.Since(start);runtime.ReadMemStats(&b)
    if e!=nil||!reflect.DeepEqual(v.nodes,ref.nodes)||!reflect.DeepEqual(v.children,ref.children){t.Fatal(tag,size,e)}
    all[size]=append(all[size],stats{rr.bytes,rr.calls,b.TotalAlloc-a.TotalAlloc,dur})
   }
  }
  // Real body interval unavailable to speculative reads, but metadata itself remains available.
  var off int64
  for _,q:=range ref.nodes{if q.kind==1&&q.data.n>8192{off=q.data.off+512;break}}
  if off>0{
   r:=narMetaReject3600{r:f,lo:off,hi:off+64};direct,e:=OpenNAR(r,st.Size(),0,0);if e!=nil{t.Fatal("unrelated payload baseline",e)}
   cache:=&narMetaWindow3600{r:r,base:0,end:st.Size(),buf:make([]byte,4096)};v,e:=OpenNAR(cache,st.Size(),0,0);if e!=nil||cache.fallback==0||!reflect.DeepEqual(v.nodes,direct.nodes){t.Fatal("speculative failure must preserve baseline",e,cache.fallback)}
  }
  f.Close();fmt.Printf("actual %s nodes=%d direct=%+v 128=%+v 256=%+v 512=%+v 1KiB=%+v 2KiB=%+v 4KiB=%+v\n",tag,ref.NodeCount(),all[0],all[128],all[256],all[512],all[1024],all[2048],all[4096])
 }
 // Selected NAR base need not align underlying source; no prefetch outside the selection.
 raw,e:=os.ReadFile(base+"listing3588-fixtures/valid.nar");if e!=nil{t.Fatal(e)};pref:=append(bytes.Repeat([]byte{3},13),raw...);pref=append(pref,bytes.Repeat([]byte{4},11)...)
 v,e:=OpenNAR(bytes.NewReader(raw),int64(len(raw)),0,0);if e!=nil{t.Fatal(e)}
 w:=&narMetaWindow3600{r:bytes.NewReader(pref),base:13,end:13+int64(len(raw)),buf:make([]byte,4096)}
 q,e:=OpenNAR(w,int64(len(pref)),13,int64(len(raw)));if e!=nil||!reflect.DeepEqual(q.nodes,v.nodes){t.Fatal("selected extent",e)}
 _=sha256.Sum256(raw)
}
