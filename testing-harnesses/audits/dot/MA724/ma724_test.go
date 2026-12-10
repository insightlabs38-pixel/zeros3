package main
import(
 "os"
 "runtime"
 "slices"
 "strings"
 "testing"
 "time"
)

func TestMA724AuthenticNames(t *testing.T){
 corpus:=os.Getenv("MA724_NAMES")
 if corpus==""{t.Skip("set MA724_NAMES")}
 raw,e:=os.ReadFile(corpus);mustOK(t,e)
 groups:=map[string][]string{}
 for _,k:=range strings.Split(strings.TrimSpace(string(raw)),"\n"){
  p,_,ok:=strings.Cut(k,"/");if !ok||p!="go"&&p!="z"{t.Fatal("namespace cohort")}
  groups[p]=append(groups[p],k)
 }
 root:=t.TempDir()
 w,e:=openStore(root,true,true);mustOK(t,e);mustOK(t,w.CreateBucket("b"))
 for _,g:=range []string{"go","z"}{
  row:=groups[g]
  if len(row)!=1440||!slices.IsSorted(row){t.Fatal("invalid fixture")}
  for i,k:=range row{
   if i>0&&k==row[i-1]{t.Fatal("duplicate key")}
   _,e:=w.PutObject("b",k,[]byte("constant fixture payload"),"",nil);mustOK(t,e)
  }
 }
 w.sealSegments();mustOK(t,w.nsConsolidate(true));mustOK(t,w.Close())
 defer func(){ma722WordCompare=false}()
 for _,ckpt:=range []bool{true,false}{
  r,e:=openStore(root,false,ckpt);mustOK(t,e);mustOK(t,r.Degraded());if (r.ns.gen!=nil)!=ckpt{t.Fatal("unexpected open lane")}
  for _,g:=range []string{"go","z"}{
   keys:=groups[g]
   for _,size:=range []int{1,20}{
    check:=func(k int) {
     p,e:=r.ListObjectsV2("b",g+"/","",keys[k],size);mustOK(t,e)
     if len(p.contents)!=size||!p.truncated{t.Fatal("list shape")}
     for i,v:=range p.contents{if v.key!=keys[k+i+1]{t.Fatalf("result %q want %q",v.key,keys[k+i+1])}}
    }
    for _,alt:=range []bool{false,true}{
     ma722WordCompare=alt
     for i:=range 200 {check((i*317+9)%1400)}
    }
    for round:=range 7 {
     arms:=[]bool{false,true,false};if round%2!=0{arms=[]bool{true,false,true}}
     for slot,alt:=range arms{
      ma722WordCompare=alt
      runtime.GC()
      var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      start,c0:=time.Now(),df61CPU()
      total:=0
      for i:=range 480 {
       k:=(i*317+round*29)%1400
       p,e:=r.ListObjectsV2("b",g+"/","",keys[k],size);if e!=nil{t.Fatal(e)};total+=len(p.contents)
      }
      wall,cpu:=time.Since(start),df61CPU()-c0;runtime.ReadMemStats(&b)
      if total!=480*size{t.Fatal("timed count")}
      t.Logf("MA724 cohort=%s checkpoint=%t page=%d round=%d slot=%d word=%t cpu_us=%d wall_us=%d alloc_B=%d",g,ckpt,size,round,slot,alt,cpu.Microseconds(),wall.Microseconds(),b.TotalAlloc-a.TotalAlloc)
     }
    }
   }
  }
  mustOK(t,r.Close())
 }
}
