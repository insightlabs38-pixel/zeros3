package main
import (
 "bytes"
 "encoding/json"
 "fmt"
 "runtime"
 "testing"
 "time"
)
func TestMA2457LargerDeepVerifySelection(t *testing.T){
 defer ma2455Old.Store(false)
 for _,row:=range []struct{name string;n int;different bool}{{"shared",32768,false},{"distinct",16384,true}}{
  t.Run(row.name,func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   for i:=range row.n {
    key:=fmt.Sprintf("k-%08d",i)
    body:=[]byte("small payload chosen to keep representation roots absent")
    if row.different{body=append(body,[]byte(key)...)}
    _,e=s.PutObject("b",key,body,"text/plain",nil);mustOK(t,e)
   }
   ma2455Old.Store(true)
   initial,e:=s.Verify(true);mustOK(t,e)
   if !initial.OK()||initial.RepresentationsVerified!=0||initial.CurrentRootCount!=row.n{t.Fatalf("unexpected deep Verify baseline %+v",initial)}
   want,e:=json.Marshal(initial);mustOK(t,e)
   for r:=range 3 {for i:=range 3{
    mode:=(r+i)%3
    ma2455Old.Store(mode!=2)
    runtime.GC()
    var before,after runtime.MemStats;runtime.ReadMemStats(&before)
    start:=time.Now();out,e:=s.Verify(true);ns:=time.Since(start).Nanoseconds()
    runtime.ReadMemStats(&after)
    mustOK(t,e);wire,e:=json.Marshal(out);mustOK(t,e)
    if !bytes.Equal(wire,want){t.Fatal("full result changed",row.name,mode,r)}
    t.Logf("MA2457 row shape=%s rep=%d mode=%d refs=%d total_ns=%d rep_ns=%d allocated=%d",
     row.name,r,mode,row.n,ns,ma2455Phase.Load(),after.TotalAlloc-before.TotalAlloc)
   }}
  })
 }
}
