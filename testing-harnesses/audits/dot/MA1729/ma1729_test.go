package main
import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA1729OfflineReconstructionRecordHints(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 for _,fixture:=range []string{"b5","release"}{
  t.Run(fixture,func(t *testing.T){
   var l *authLab
   if fixture=="b5"{l=b5Family(t)}else{
    l=newAuthLab(t)
    oldMin,oldSize:=authWindowMin,authWindowSize
    authWindowMin,authWindowSize=1<<20,256<<10
    defer func(){authWindowMin,authWindowSize=oldMin,oldSize}()
    for i:=range 3{
     body,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d-file0",i));mustOK(t,e)
     l.put(fmt.Sprintf("k/v%d",i),body)
    }
    l.reclaim()
    if r:=l.migrate(AuthPolicy{MaxDepth:2,MaxBases:1,MinSaving:0.05,AllowDelta:true});r.Admitted<2{t.Fatal("holdout did not migrate deltas")}
    l.reclaim()
   }
   defer l.close()
   l.close();b5Repack(t,l.dir,repackOptions{BlockLog:15});l.open()
   live:=b5Live(t,l.s)
   good,e:=l.s.planRecon(live,true);mustOK(t,e)
   if good.Probes==0||good.Planned==0{t.Fatal("probe family not exercised")}
   for pair:=range 5{
    for step:=range 2{
     arm:=(pair+step)%2
     var m,n runtime.MemStats
     runtime.ReadMemStats(&m);start:=time.Now()
     p,e:=l.s.planReconWithRecordHints(live,true,arm==1)
     ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&n)
     mustOK(t,e)
     if !reflect.DeepEqual(p,good){t.Fatal("entire native plan differs")}
     t.Logf("MA1729 row fixture=%s pair=%d arm=%d ns=%d allocated=%d allocations=%d ctx_size=%d probes=%d",fixture,pair,arm,ns,n.TotalAlloc-m.TotalAlloc,n.Mallocs-m.Mallocs,reflect.TypeOf(authCtx{}).Size(),p.Probes)
    }
   }
   l.exact("offline hint plan does not alter bytes")
  })
 }
}
