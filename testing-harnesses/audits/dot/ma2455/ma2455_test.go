package main
import(
 "bytes"
 "encoding/json"
 "fmt"
 "runtime"
 "testing"
 "time"
)
func TestMA2455ActualDeepVerifyJobs(t *testing.T){
 defer ma2455Old.Store(false)
 for _,reps:=range []int{0,12}{
  t.Run(fmt.Sprint(reps),func(t *testing.T){
   var s *Store
   if reps!=0{s=repOpenStore(t,repModeShadow)}else{
    var e error;s,e=OpenStore(t.TempDir());mustOK(t,e)
    t.Cleanup(func(){mustOK(t,s.Close())})
    mustOK(t,s.CreateBucket("b"))
   }
   const n=4096
   for i:=range n{
    key:=fmt.Sprintf("raw-%05d",i)
    content:=[]byte("the small unrepresented object fixture")
    _,e:=s.PutObject("b",key,content,"text/plain",nil);mustOK(t,e)
   }
   for i:=range reps{
    key:=fmt.Sprintf("representation-%05d",i)
    b:=repTestSQLite(2055+i,4096,int64(i))
    _,e:=s.PutObject("b",key,b,"application/octet-stream",nil);mustOK(t,e)
   }
   ma2455Old.Store(true)
   ref,e:=s.Verify(true);mustOK(t,e)
   if !ref.OK()||ref.RepresentationsVerified!=reps||ref.CurrentRootCount!=n+reps{t.Fatalf("wrong actual fixture result: %+v",ref)}
   want,e:=json.Marshal(ref);mustOK(t,e)
   for rep:=range 4{for k:=range 2{
    useOld:=(rep+k)%2==0
    ma2455Old.Store(useOld)
    runtime.GC()
    var before,after runtime.MemStats;runtime.ReadMemStats(&before)
    a:=time.Now();result,e:=s.Verify(true);elapsed:=time.Since(a)
    runtime.ReadMemStats(&after)
    mustOK(t,e);got,e:=json.Marshal(result);mustOK(t,e)
    if !bytes.Equal(got,want){t.Fatal("full Verify public report changed",string(got),string(want))}
    t.Logf("MA2455 row roots=%d rep=%d stock=%v total_ns=%d rep_ns=%d allocated=%d",
     reps,rep,useOld,elapsed.Nanoseconds(),ma2455Phase.Load(),after.TotalAlloc-before.TotalAlloc)
   }}
  })
 }
}
