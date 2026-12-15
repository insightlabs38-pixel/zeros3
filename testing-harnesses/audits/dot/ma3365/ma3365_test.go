package main
import(
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA3365PointHoldout(t *testing.T){
 defer ma3365Point.Store(false)
 sizes:=[]int{32,512,4096}
 rounds:=4
 if os.Getenv("MA3365_RACE")=="1"{sizes=sizes[:2];rounds=1}
 for _,width:=range sizes{
  t.Run(fmt.Sprint(width),func(t *testing.T){
   dir,s:=pruneFixture(t,[]string{"point","tomb"},width)
   mustOK(t,s.nsConsolidate(true))
   mustOK(t,s.Close())
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("fixture does not use a published table")}
   for _,x:=range []struct{name,key string;keep int}{{"protected","point",width},{"one-selected","point",width-1},{"absent","missing",width}}{
    opt:=historyPruneOptions{Bucket:"b",Key:x.key,KeepLast:pruneKeep(x.keep)}
    ma3365Point.Store(false)
    want:=mustPrunePlan(t,s,opt)
    for round:=range rounds{
     for arm:=range 4{
      ma3365Point.Store(arm==1||arm==2)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      start:=time.Now()
      got:=mustPrunePlan(t,s,opt)
      ns:=time.Since(start).Nanoseconds()
      runtime.ReadMemStats(&b)
      if !reflect.DeepEqual(want,got){t.Fatal("point snapshot changed",x.name,round,arm)}
      t.Logf("MA3365 sample rows=%d mode=%s round=%d arm=%d selected=%d ns=%d allocated=%d",width,x.name,round,arm,got.HistoricalSelected,ns,b.TotalAlloc-a.TotalAlloc)
     }
    }
   }
   mustPutObject(t,s,"b","point",[]byte("overlay version"),"text/plain",nil)
   // A new dead overlay row must win over prior published rows.
   s.mu.Lock();s.histSet("b","tomb",nil);s.mu.Unlock()
   for _,o:=range []historyPruneOptions{
    {Bucket:"b",Key:"point",KeepLast:pruneKeep(width+1)},
    {Bucket:"b",Key:"point",KeepLast:pruneKeep(width)},
    {Bucket:"b",Key:"tomb",KeepLast:pruneKeep(0)},
   }{
    ma3365Point.Store(false);want:=mustPrunePlan(t,s,o)
    ma3365Point.Store(true);got:=mustPrunePlan(t,s,o)
    if !reflect.DeepEqual(want,got){t.Fatal("overlay or tombstone point changed",o.Key,got,want)}
    if o.Key=="tomb"&&(got.HistoricalExamined!=0||got.HistoricalSelected!=0){t.Fatal("missing tombstone control")}
   }
  })
 }
 t.Log("MA3365 exact point lookup plans, mixed selection, overlay precedence and tombstones")
}
