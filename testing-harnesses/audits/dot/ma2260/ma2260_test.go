//go:build linux

package main

import(
 "crypto/sha256"
 "fmt"
 "runtime"
 "syscall"
 "testing"
)

func ma2260CPU() int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA2260RealOffloadPlannerGeometry(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2255PlanMode.Store(0)
 defer func(){ma2260Groups=nil}()
 // Shrink native pack geometry to fit 384 real packs on the audit machine.
 oldMin,oldTarget,oldSmall:=directPackMinBytes,directPackTarget,smallObjectSegments
 directPackMinBytes,directPackTarget,smallObjectSegments=16<<10,24<<10,false
 defer func(){directPackMinBytes,directPackTarget,smallObjectSegments=oldMin,oldTarget,oldSmall}()
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("releases"))
 for gen:=range 3 {
  for i:=range 128{
   body:=b4Body(22600000+gen*128+i,24<<10)
   _,e:=s.PutObject("releases",fmt.Sprintf("source/%03d",i),body,"application/octet-stream",nil)
   mustOK(t,e)
  }
 }
 mustOK(t,s.Close())
 moved,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 if moved.PacksMoved<300{t.Fatal("expected at least 300 real native cold packs",moved.PacksMoved)}
 origin:=newDF22Remote(t)
 df22Init(t,dir,origin,"compare")
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 for _,lane:=range []string{"all_single","grouped"}{
  t.Run(lane,func(t *testing.T){
   o:=DefaultRemoteOffloadOptions()
   if lane=="all_single"{o.BundleBelow=1}else{o.BundleBelow=32<<10;o.BundleTarget=64<<10}
   var base RemoteOffloadReport
   var exact [32]byte
   for rep:=range 7{
    for arm:=range 4{
     mode:=(rep+arm)%4;ma2255PlanMode.Store(int32(mode));ma2260Groups=nil
     runtime.GC()
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before);start:=ma2260CPU()
     got,e:=s.remoteOffload(o);mustOK(t,e)
     cpu:=ma2260CPU()-start;runtime.ReadMemStats(&after)
     h:=sha256.New()
     for _,g:=range ma2260Groups{
      h.Write([]byte{byte(len(g))})
      for _,m:=range g{h.Write([]byte(m.info.id))}
     }
     hash:=[32]byte(h.Sum(nil))
     if rep==0&&arm==0{base,exact=got,hash}
     if got!=base||hash!=exact||len(ma2260Groups)!=got.Objects{t.Fatalf("native dry report/group order changed: %s %d",lane,mode)}
     if got.Packs<300||lane=="grouped"&&got.Bundles==0||lane=="all_single"&&got.Bundles!=0{t.Fatal("unexpected actual pack geometry",got)}
     t.Logf("MA2260 row lane=%s rep=%d mode=%d packs=%d groups=%d bundles=%d cpu=%d alloc=%d allocs=%d digest=%x",lane,rep,mode,got.Packs,got.Objects,got.Bundles,cpu,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs,hash)
    }
   }
  })
 }
}
