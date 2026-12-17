package main
import(
 "context"
 "runtime"
 "slices"
 "maps"
 "testing"
 "time"
)
func TestMA4610RemoteProofTail(t *testing.T){
 r:=newDF22Remote(t)
 for _,shape:=range []struct{name string;below int64}{
  {"individual",0},{"bundle",2<<20},
 } {
  t.Run(shape.name,func(t *testing.T){
   dir,_:=df38Setup(t,r,"ma4610/"+shape.name,6,shape.below)
   objs,e:=imageRemoteInventory(dir);if e!=nil{t.Fatal(e)}
   packs,bundles:=0,0
   var wanted int64
   for _,o:=range objs{
    if o.entry.Kind==1{packs++}else if o.entry.Kind==2{bundles++}
    wanted+=o.entry.Size
   }
   if wanted==0||((shape.below>0)!=(bundles>0))||(shape.below==0&&packs<2){t.Fatal("remote proof fixture",packs,bundles,wanted)}
   cfg,e:=readRemoteConfig(dir);if e!=nil{t.Fatal(e)}
   remote:=newRemoteStore(cfg);defer remote.close()
   keys:=slices.Sorted(maps.Keys(objs))
   all:=[]func(context.Context,*remoteStore,string,*imageObject)error{
    verifyRemoteObject,verifyRemoteObjectNoPackTail4610,
   }
   run:=func(arm int){
    for _,k:=range keys{
     if e:=all[arm](t.Context(),remote,k,objs[k]);e!=nil{t.Fatal("full remote proof",shape.name,k,e)}
    }
   }
   run(0);run(1)
   for round:=0;round<4;round++{
    for j:=0;j<2;j++{
     arm:=(j+round)%2
     before:=remote.snapshot()
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     start:=time.Now()
     run(arm)
     dt:=time.Since(start)
     runtime.ReadMemStats(&b)
     after:=remote.snapshot()
     if after.Gets-before.Gets!=int64(len(keys))||after.GetBytes-before.GetBytes!=wanted{
      t.Fatal("changed proof I/O",before,after,wanted)
     }
     t.Logf("MA4610 shape=%s variant=%t rounds=%d packs=%d bundles=%d verified=%d gets=%d alloc=%d elapsed_us=%d",shape.name,arm==1,round,packs,bundles,wanted,after.Gets-before.Gets,b.TotalAlloc-a.TotalAlloc,dt.Microseconds())
    }
   }
  })
 }
}
