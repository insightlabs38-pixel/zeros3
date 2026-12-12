package main
import(
 "fmt"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1758AuthorityReportRecordSizes(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes,ma1758Sizes=old,oldT,0}()
 for _,mixed:=range []bool{false,true}{
  t.Run(fmt.Sprint(mixed),func(t *testing.T){
   agWanted,agTargetBytes=!mixed,16<<10
   l:=newAuthLab(t);defer l.close()
   s:=l.s
   for i:=range 512{
    if mixed&&i==192{agWanted=true}
    k:=fmt.Sprintf("k-%04d",i)
    l.put(k,b5Text(uint64(710000+i),12<<10+(i%5)*1024))
    m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
    if i%5==0{mustOK(t,s.DeleteObject("b",k));delete(l.want,k)}
   }
   zero:=0
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&plan))
   ma1758Sizes=0
   want,e:=s.computeStats(statsScope{});mustOK(t,e)
   if want.Authority==nil||want.Authority.OrphanRecords<50||want.Authority.RecordFileBytes==0{t.Fatal("native status fixture does not exercise live and orphan authorities")}
   for pair:=range 7{for step:=range 4{
    arm:=(pair+step)%4;ma1758Sizes=arm
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);ts:=time.Now()
    got,e:=s.computeStats(statsScope{})
    ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b);mustOK(t,e)
    if !reflect.DeepEqual(want,got){t.Fatal("native report changed")}
    t.Logf("MA1758 row mixed=%v pair=%d arm=%d ns=%d alloc=%d allocations=%d orphans=%d frame_bytes=%d",mixed,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.Authority.OrphanRecords,got.Authority.RecordFileBytes)
   }}
  })
 }
}
