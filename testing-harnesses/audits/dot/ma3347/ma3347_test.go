package main
import (
 "fmt"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3347Ordinals(t *testing.T){
  with:=[]string{"É","/","aaa/j","aaa/j/1","aaa","a","ñ","ñ/a","aaa/ǘ"}
  p,s:=pruneFixture(t,with,5)
  cutoff:=time.Now().Add(48*time.Hour)
  plan:=func(s *Store){
    for _,o:=range []historyPruneOptions{
      {Bucket:"b",KeepLast:pruneKeep(2)},
      {Bucket:"b",Prefix:"aaa",KeepLast:pruneKeep(2)},
      {Bucket:"b",Prefix:"aaa/",KeepLast:pruneKeep(2),OlderThan:time.Hour,Now:cutoff},
      {Bucket:"b",Prefix:"none",KeepLast:pruneKeep(0)},
      {Bucket:"b",Key:"ñ",KeepLast:pruneKeep(2)},
      {Bucket:"b",Key:"absent",KeepLast:pruneKeep(0)},
      {Bucket:"b",KeepLast:pruneKeep(30)},
      {Bucket:"missing",KeepLast:pruneKeep(2)},
      {Bucket:"b",Prefix:"aaa",Key:"aaa/j",KeepLast:pruneKeep(2)},
      {Bucket:"b",KeepLast:pruneKeep(-1)},
    }{
       a,x:=s.PlanHistoryPrune(o)
       b,y:=s.ma3347PlanHistoryPrune(o)
       if fmt.Sprint(x)!=fmt.Sprint(y)||!reflect.DeepEqual(a,b){t.Fatalf("plan/error changed: %+v %v/%v",o,x,y)}
    }
  }
  plan(s);s.Close()
  s,e:=OpenStore(p);mustOK(t,e);defer s.Close();plan(s)
  t.Log("MA3347 exact live and reopened selections, order, no match, checked options")
}
func TestMA3347NativePrice(t *testing.T){
   keys:=make([]string,1024)
   for i:=range keys{keys[i]=fmt.Sprintf("zone/%02d/prefix/asset-%06d",i%24,i)}
   _,s:=pruneFixture(t,keys,5);defer s.Close()
   for _,x:=range []struct{name string; keep int}{{"fully-protected",9},{"one-selected-per-key",3},{"dense",0}}{
     opt:=historyPruneOptions{Bucket:"b",KeepLast:pruneKeep(x.keep)}
     want,e:=s.PlanHistoryPrune(opt);mustOK(t,e)
     for round:=range 4{
        for arm:=range 4{
            runtime.GC()
            var a,b runtime.MemStats
            runtime.ReadMemStats(&a)
            now:=time.Now()
            var got HistoryPruneResult
            var err error
            if arm==1{got,err=s.ma3347PlanHistoryPrune(opt)}else if arm==2{got,err=s.ma3347PlanHistoryPrune(opt)}else{got,err=s.PlanHistoryPrune(opt)}
            ns:=time.Since(now).Nanoseconds()
            runtime.ReadMemStats(&b)
            mustOK(t,err)
            if !reflect.DeepEqual(got,want){t.Fatal("plan changed",x.name,arm,round)}
            t.Logf("MA3347 sample workload=%s round=%d arm=%d keys=%d versions=%d selected=%d ns=%d allocated=%d",x.name,round,arm,got.KeysMatched,got.HistoricalExamined,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc)
        }
     }
   }
   t.Log("MA3347 exact native 1024-key plans")
}
