package main
import(
 "fmt"
 "os"
 "runtime"
 "sort"
 "strconv"
 "sync"
 "testing"
 "time"
)
func TestMA214ConcurrentListing(t *testing.T){
 root:=os.Getenv("LR140_ROOT")
 if root==""{t.Skip("set native fixture")}
 profile:=os.Getenv("LR140_PROFILE")
 workers,e:=strconv.Atoi(os.Getenv("MA214_USERS"))
 if e!=nil||workers<1||workers>32{t.Fatal("invalid callers")}
 s,e:=OpenStoreShared(root)
 if e!=nil{t.Fatal(e)}
 defer s.Close()
 const size=32
 var cursors []string
 var sigs []string
 cursor:=""
 lr140Threshold,lr140Reuse,ma214Geometry=8,false,0
 for j:=range 4{
  if j!=0&&cursor==""{break}
  cursors=append(cursors,cursor)
  sig,last,truncated,e:=lr140Sig(s,profile,"/",cursor,size)
  if e!=nil{t.Fatal(e)}
  sigs=append(sigs,sig)
  cursor=last
  if !truncated{cursor=""}
 }
 const calls=16
 type scheme struct{reuse bool;geometry int}
 set:=[]scheme{{false,0},{true,0},{true,2}}
 for rep:=range 10{
  for i:=range len(set){
   mode:=set[(i+rep)%len(set)]
   lr140Reuse,ma214Geometry=mode.reuse,mode.geometry
   var wg sync.WaitGroup
   durations:=make([]int64,workers*calls)
   saved:=make([]listObjectsV2Page,workers*calls)
   expected:=make([]int,workers*calls)
   errs:=make([]error,workers*calls)
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   start:=time.Now()
   for w:=range workers{
    wg.Go(func(){
     for j:=range calls{
      k:=(w+j)%len(cursors)
      n:=w*calls+j
      t:=time.Now()
      saved[n],errs[n]=s.ListObjectsV2("bench",profile+"/","/",cursors[k],size)
      durations[n]=time.Since(t).Nanoseconds()
      expected[n]=k
     }
    })
   }
   wg.Wait()
   dt:=time.Since(start)
   runtime.ReadMemStats(&b)
   for j,p:=range saved{if errs[j]!=nil||lr140PageSig(p)!=sigs[expected[j]]{t.Fatal("concurrent semantic mismatch",j,errs[j])}}
   sort.Slice(durations,func(i,j int)bool{return durations[i]<durations[j]})
   fmt.Printf("MA214CON profile=%s users=%d geometry=%d reuse=%v rep=%d ns=%d p95=%d heap=%d alloc=%d calls=%d\n",profile,workers,mode.geometry,mode.reuse,rep,dt.Nanoseconds(),durations[(len(durations)*95+99)/100-1],b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(durations))
  }
 }
}
