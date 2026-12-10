package main
import("bytes";"crypto/sha256";"fmt";"math/rand";"os";"path/filepath";"runtime";"slices";"time")
type impl func([]byte)(*repDesc,int,error)
var keep *repDesc

func bench(name string, refs []repChunkRef) {
 d:=&repDesc{Refs:refs}
 for _,r:=range refs{d.Size+=int64(r.Len)}
 b:=d.appendTo(nil)
 a,n,e:=parseRepDesc(b);if e!=nil||n!=len(b){panic(fmt.Sprint(name,n,e))}
 fs:=[]impl{parseRepDesc,ma1144Width,ma1144Fused}
 for _,f:=range fs{
  x,n,e:=f(b)
  if e!=nil||n!=len(b)||x.Size!=a.Size||!slices.Equal(x.Refs,a.Refs)||!slices.Equal(x.offs,a.offs)||!bytes.Equal(x.appendTo(nil),b){panic("descriptor identity")}
 }
 rr:=rand.New(rand.NewSource(441))
 loops:=max(50,400000/len(refs))
 for round:=0;round<7;round++{
  for _,arm:=range rr.Perm(len(fs)){
   runtime.GC();var a,bm runtime.MemStats;runtime.ReadMemStats(&a)
   start:=time.Now()
   for range loops {var e error;keep,_,e=fs[arm](b);if e!=nil{panic(e)}}
   dt:=time.Since(start)
   runtime.ReadMemStats(&bm)
   fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\n",name,len(refs),round,arm,dt.Nanoseconds()/int64(loops),(bm.TotalAlloc-a.TotalAlloc)/uint64(loops),(bm.Mallocs-a.Mallocs)/uint64(loops))
  }
 }
}
func main(){
 for _,path:=range os.Args[1:]{
  data,err:=os.ReadFile(path);if err!=nil{panic(err)}
  var r []repChunkRef
  for len(data)>0{n:=findCDCBoundary(data);r=append(r,repChunkRef{sha256.Sum256(data[:n]),uint32(n)});data=data[n:]}
  bench(filepath.Base(filepath.Dir(path))+"/"+filepath.Base(path),r)
 }
 r:=make([]repChunkRef,8192)
 for i:=range r{r[i].SHA=sha256.Sum256([]byte(fmt.Sprint(i)));r[i].Len=4096}
 bench("synthetic/8192",r)
}
