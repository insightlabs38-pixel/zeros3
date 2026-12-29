package main
import("crypto/sha256";"encoding/json";"fmt";"io";"math/rand";"os";"runtime";"sort";"testing";"time";"unsafe")
type listReadCount3599 struct{r io.ReaderAt;bytes,calls int64}
func(r *listReadCount3599)ReadAt(p []byte,o int64)(int,error){n,e:=r.r.ReadAt(p,o);r.bytes+=int64(n);r.calls++;return n,e}
func TestNARRepeatedOpenIndex3599(t *testing.T){
 var all map[string]map[string]struct{Type string;Size,NarOffset int64}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3544/out/entries.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(b,&all);e!=nil{t.Fatal(e)}
 base:="/workspace/scratch/59970b1bf780/zs-nar3543/"
 for _,tag:=range []string{"original","holdout"}{
  f,e:=os.Open(base+tag+".nar");if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)}
  rr:=&listReadCount3599{r:f};proof,e:=OpenNAR(rr,st.Size(),0,0);if e!=nil{t.Fatal(e)};initBytes,initCalls:=rr.bytes,rr.calls
  paths:=[]string{};for p,x:=range all[tag]{if x.Type=="regular"&&x.Size>0{paths=append(paths,p)}};sort.Strings(paths);rand.New(rand.NewSource(3599)).Shuffle(len(paths),func(i,j int){paths[i],paths[j]=paths[j],paths[i]});paths=paths[:min(96,len(paths))]
  type sample struct{path string;off,n int64;sha [32]byte}
  qs:=[]sample{};for i,p:=range paths{x:=all[tag][p];n:=min(int64(4096),x.Size);off:=int64(i)*7919%(x.Size-n+1);tmp:=make([]byte,n);if _,e=f.ReadAt(tmp,x.NarOffset+off);e!=nil{t.Fatal(e)};qs=append(qs,sample{p,off,n,sha256.Sum256(tmp)})}
  type metrics struct{Read,Calls int64;Alloc uint64;Wall time.Duration}
  run:=func(mode int)metrics{
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();rr:=&listReadCount3599{r:f};var fixed *NARView
   if mode==1{var e error;fixed,e=OpenNAR(rr,st.Size(),0,0);if e!=nil{t.Fatal(e)}}
   for _,q:=range qs{
    v:=fixed
    if mode==0{var e error;v,e=OpenNAR(rr,st.Size(),0,0);if e!=nil{t.Fatal(e)}}
    if mode==2{cp:=*proof;cp.r=rr;cp.owner=nil;v=&cp}
    n,e:=v.Lookup(q.path);if e!=nil{t.Fatal(e)};fr,e:=v.OpenFile(n.ID);if e!=nil{t.Fatal(e)};buf:=make([]byte,q.n);if _,e=fr.ReadAt(buf,q.off);e!=nil||sha256.Sum256(buf)!=q.sha{t.Fatal(q.path,e)}
   }
   runtime.ReadMemStats(&b);return metrics{rr.bytes,rr.calls,b.TotalAlloc-a.TotalAlloc,time.Since(start)}
  }
  var arms [3][2]metrics;for j:=0;j<2;j++{for i:=0;i<3;i++{k:=i;if j==1{k=2-i};arms[k][j]=run(k)}}
  indexBytes:=uint64(cap(proof.nodes))*uint64(unsafe.Sizeof(narIndexNode{}))+uint64(cap(proof.children))*uint64(unsafe.Sizeof(int(0)))
  fmt.Printf("actual %s nodes=%d initial=%d bytes/%d calls index-capacity=%d queries=%d per-open=%+v one-handle=%+v reusable-index=%+v\n",tag,proof.NodeCount(),initBytes,initCalls,indexBytes,len(qs),arms[0],arms[1],arms[2])
  f.Close()
 }
}
