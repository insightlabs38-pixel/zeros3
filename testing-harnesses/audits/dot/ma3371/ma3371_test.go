package main

import (
 "bytes"
 "fmt"
 "slices"
 "testing"
)

func TestMA3371CombinedLiveAndReplay(t *testing.T){
 dir,s:=pruneFixture(t,[]string{"key-a","key-b"},160)
 mustOK(t,s.nsConsolidate(true))
 mustOK(t,s.Close())
 var e error
 s,e=OpenStore(dir);mustOK(t,e)
 if s.ns.gen==nil||!s.ns.gen.meta.Published{t.Fatal("protected plan did not use a real published namespace")}
 defer func(){if s!=nil{s.Close()}}()
 a:=pruneHistoryIDs(t,s,"b","key-a")
 b:=pruneHistoryIDs(t,s,"b","key-b")
 seq:=s.journal.nextSeq
 point:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Key:"key-a",KeepLast:pruneKeep(160)})
 countOnly,n,e:=s.histPrunePoint(nsKey("b","key-a"),point.KeepLast);mustOK(t,e)
 if countOnly!=nil||n!=160||point.HistoricalExamined!=160||point.HistoricalSelected!=0{t.Fatal("protected published point did not count without entries",n,point.HistoricalExamined)}
 mustOK(t,s.ApplyHistoryPrune(&point))
 if !point.Applied||s.journal.nextSeq!=seq{t.Fatal("protected point wrote a frame")}
 keep:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Prefix:"key-",KeepLast:pruneKeep(160)})
 if keep.HistoricalSelected!=0||keep.HistoricalExamined!=320{t.Fatal("bad fully protected plan",keep.HistoricalSelected,keep.HistoricalExamined)}
 mustOK(t,s.ApplyHistoryPrune(&keep))
 if !keep.Applied||s.journal.nextSeq!=seq{t.Fatal("fully protected plan wrote a frame")}
 plan:=mustPrunePlan(t,s,historyPruneOptions{Bucket:"b",Prefix:"key-",KeepLast:pruneKeep(156)})
 if plan.HistoricalSelected!=8||len(plan.Versions)!=8 {t.Fatal("bad sparse selection",plan.HistoricalSelected)}
 mustOK(t,s.applyHistoryPrune(&plan,1))
 if !plan.Applied||plan.JournalFrames!=8||plan.VersionsPruned!=8||
    !slices.Equal(pruneHistoryIDs(t,s,"b","key-a"),a[4:])||
    !slices.Equal(pruneHistoryIDs(t,s,"b","key-b"),b[4:]){t.Fatal("sparse frames differ",plan.JournalFrames,plan.VersionsPruned)}
 mustOK(t,s.Close());s=nil
 s,e=OpenStore(dir);mustOK(t,e)
 if !slices.Equal(pruneHistoryIDs(t,s,"b","key-a"),a[4:])||!slices.Equal(pruneHistoryIDs(t,s,"b","key-b"),b[4:]){
   t.Fatal("same history did not survive reopen")
 }
 for _,k:=range []string{"key-a","key-b"}{
  if !bytes.Equal(df50Served(t,s,k),[]byte(fmt.Sprintf("%s generation 160",k))){t.Fatal("current bytes differ",k)}
 }
 t.Log("MA3371 exact fully protected point and prefix no-frame, then eight sparse frames, current and reopened history")
}
