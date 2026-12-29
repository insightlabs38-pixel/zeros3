package main
import("fmt";"io";"os";"reflect";"runtime";"testing";"time")
type narCountLRU3610 struct{r io.ReaderAt;n,c int64}
func(r *narCountLRU3610)ReadAt(p []byte,o int64)(int,error){n,e:=r.r.ReadAt(p,o);r.n+=int64(n);r.c++;return n,e}
type rejectLRU3610 struct{r io.ReaderAt;lo,hi int64}
func(r rejectLRU3610)ReadAt(p []byte,o int64)(int,error){if o<r.hi&&o+int64(len(p))>r.lo{return 0,fmt.Errorf("unavailable unselected payload")};return r.r.ReadAt(p,o)}
func TestNARMetadataLRU3610(t *testing.T){
 for _,tag:=range []string{"original","holdout","listing3588-fixtures/valid"}{
  f,e:=os.Open("/workspace/scratch/59970b1bf780/zs-nar3543/"+tag+".nar");if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};ref,e:=OpenNAR(f,st.Size(),0,0);if e!=nil{t.Fatal(e)}
  type stat struct{B,C int64;Alloc uint64;Wall time.Duration}
  for _,page:=range []int{128,256,512,1024,4096}{for _,slots:=range []int{1,2,4}{var data []stat;for j:=0;j<3;j++{runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);rr:=&narCountLRU3610{r:f};w:=newNarMetaWindowLRU3610(rr,0,st.Size(),page,slots);begin:=time.Now();v,e:=OpenNAR(w,st.Size(),0,0);elapsed:=time.Since(begin);runtime.ReadMemStats(&b);if e!=nil||!reflect.DeepEqual(v.nodes,ref.nodes)||!reflect.DeepEqual(v.children,ref.children){t.Fatal(tag,page,slots,e)};data=append(data,stat{rr.n,rr.c,b.TotalAlloc-a.TotalAlloc,elapsed})};fmt.Printf("actual %s page=%d slots=%d cap=%d result=%+v\n",tag,page,slots,page*slots,data)}}
  for _,q:=range ref.nodes{if q.kind==1&&q.data.n>8192{r:=rejectLRU3610{r:f,lo:q.data.off+512,hi:q.data.off+576};w:=newNarMetaWindowLRU3610(r,0,st.Size(),4096,4);v,e:=OpenNAR(w,st.Size(),0,0);if e!=nil||w.fallback!=1||!reflect.DeepEqual(v.nodes,ref.nodes){t.Fatal("fallback on unselected payload",e,w.fallback)};break}}
  f.Close()
 }
}
