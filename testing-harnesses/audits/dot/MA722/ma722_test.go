package main
import(
 "fmt"
 "runtime"
 "strings"
 "testing"
 "time"
)

func TestMA722CheckpointListComparator(t *testing.T){
 root:=t.TempDir()
 w,e:=openStore(root,true,true);mustOK(t,e)
 mustOK(t,w.CreateBucket("b"))
 prefixes:=[]string{"s/","long/"+strings.Repeat("abcdefghijkl",8)+"/"}
 for _,base:=range prefixes{
  for i:=range 1800{
   _,e:=w.PutObject("b",fmt.Sprintf("%s%05d",base,i),[]byte("fixed body"),"",nil);mustOK(t,e)
  }
 }
 w.sealSegments();mustOK(t,w.nsConsolidate(true));mustOK(t,w.Close())
 r,e:=openStore(root,false,true);mustOK(t,e);defer r.Close();mustOK(t,r.Degraded())
 if r.ns.gen==nil{t.Fatal("checkpoint not loaded")}
 call:=func(prefix string,k,size int) (listObjectsV2Page,error){
  return r.ListObjectsV2("b",prefix,"",fmt.Sprintf("%s%05d",prefix,k),size)
 }
 for _,prefix:=range prefixes{
  for _,size:=range []int{1,20}{
   // Exercise both implementations before timing; no cold-page claim.
   for _,alt:=range []bool{false,true}{
    ma722WordCompare=alt
    for i:=range 300{
     k:=(i*821+19)%1750
     p,e:=call(prefix,k,size);mustOK(t,e)
     if len(p.contents)!=size||!p.truncated{t.Fatal("bad list shape")}
     for j,o:=range p.contents{if o.key!=fmt.Sprintf("%s%05d",prefix,k+j+1){t.Fatalf("unexpected key %q",o.key)}}
    }
   }
   for round:=range 9{
    lanes:=[]bool{false,true,false};if round%2==1{lanes=[]bool{true,false,true}}
    for slot,alt:=range lanes{
     ma722WordCompare=alt
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     c,start:=df61CPU(),time.Now()
     hits:=0
     for i:=range 640{
      k:=(i*821+round*79)%1750
      p,e:=call(prefix,k,size)
      if e!=nil{t.Fatal(e)}
      hits+=len(p.contents)
     }
     wall,cpu:=time.Since(start),df61CPU()-c
     runtime.ReadMemStats(&b)
     if hits!=640*size{t.Fatal("wrong timed count")}
     t.Logf("MA722 key_bytes=%d page=%d round=%d slot=%d word=%t cpu_us=%d wall_us=%d alloc_B=%d",len(prefix)+5,size,round,slot,alt,cpu.Microseconds(),wall.Microseconds(),b.TotalAlloc-a.TotalAlloc)
    }
   }
  }
 }
 ma722WordCompare=false
}
