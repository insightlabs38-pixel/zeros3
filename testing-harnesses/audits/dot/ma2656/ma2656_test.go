package main

import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA2656SignedReplicaPlanningBound(t *testing.T){
 old:=ma2656EnableBound
 defer func(){ma2656EnableBound=old}()
 for _,fixture:=range []string{"curl","cmake"}{
  t.Run(fixture,func(t *testing.T){
   data,e:=os.ReadFile(os.Getenv("MA2656_"+fixture));mustOK(t,e)
   const n=100
   p:=newDF86ReplPeers(t,n)
   _,e=p.src.store.PutObject("source","seed",data,"application/octet-stream",nil);mustOK(t,e)
   objects:=make([]xmlContent,0,n)
   for i:=range n{
    k:=fmt.Sprintf("objects/%03d",i)
    _,_,e=p.src.store.CopyObject(CopyObjectRequest{SrcBucket:"source",SrcKey:"seed",DstBucket:"source",DstKey:k});mustOK(t,e)
    objects=append(objects,xmlContent{Key:k,Size:int64(len(data))})
   }
   di,e:=discoverZeroS3Sync(p.cfg.Dest);mustOK(t,e)
   ma2656EnableBound=false
   want:=&nativeReplWindow{objects:objects}
   mustOK(t,planNativeReplWindow(p.cfg,di,want))
   if len(want.commits)!=n||len(want.failures)!=0{t.Fatal("baseline failed plan")}
   for rep:=range 5{for j:=range 3{
    arm:=(rep+j)%3
    ma2656EnableBound=arm==2
    ma2656UsedBound=0
    got:=&nativeReplWindow{objects:objects}
    var a,z runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now()
    e:=planNativeReplWindow(p.cfg,di,got)
    ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
    mustOK(t,e)
    if !reflect.DeepEqual(got,want)||((ma2656UsedBound!=0)!=(arm==2)){
     t.Fatal("planning output or control was not exact")
    }
    t.Logf("MA2656 corpus=%s rep=%d arm=%d bypass=%d alloc=%d ns=%d",fixture,rep,arm,ma2656UsedBound,z.TotalAlloc-a.TotalAlloc,ns)
   }}
   if p.count("destination "+nativeBatchCommit)!=0{t.Fatal("planning benchmark dispatched a mutation")}
  })
 }
}
