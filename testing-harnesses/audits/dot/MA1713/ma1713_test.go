package main

import (
 "bytes"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA1713ReserveFamilyProbeBudget(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 l:=b5Family(t)
 s:=l.s
 defer func(){ma1713ReserveFirst=false; l.close()}()
 live:=b5Live(t,s)
 shas,e:=s.authFiles();mustOK(t,e)
 slices.SortFunc(shas,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
 var fam []*authRecord
 total,reverse,delta:=0,0,0
 for _,sha:=range shas{
  r,e:=s.authLoad(sha);mustOK(t,e)
  if r!=nil&&(r.Form==authFormPin||r.Form==authFormDelta){
   fam=append(fam,r)
   if r.Form==authFormDelta{delta++;reverse=ma1713ProbeCount(r.Size);total+=reverse}
  }
 }
 if delta<2||total<=reverse{t.Fatalf("need at least two admitted delta bodies: %d / %d",delta,total)}
 ma1713ReadAttempts=0
 f,e:=s.probeReconFamily(fam,live,total);mustOK(t,e)
 if f==nil||len(f.probes)!=total||ma1713ReadAttempts!=total{t.Fatal("incumbent good budget not exercised")}
 want:=f.layout()
 baseNow,basePlan:=s.reconEstimate(f,want)
 for pair:=range 5{
  for step:=range 2{
   arm:=(pair+step)%2
   ma1713ReserveFirst=arm==1
   ma1713ReadAttempts=0
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);start:=time.Now()
   no,e:=s.probeReconFamily(fam,live,total-1)
   elapsed:=time.Since(start);runtime.ReadMemStats(&b)
   mustOK(t,e)
   attempts:=ma1713ReadAttempts
   if no!=nil||attempts!=[2]int{total-reverse,0}[arm]{t.Fatalf("rejected family %d made %d reads",arm,attempts)}
   ma1713ReadAttempts=0
   yes,e:=s.probeReconFamily(fam,live,total);mustOK(t,e)
   if yes==nil||len(yes.probes)!=total||ma1713ReadAttempts!=total{t.Fatal("exact threshold changed")}
   got:=yes.layout();now,planned:=s.reconEstimate(yes,got)
   if !slices.Equal(want,got)||baseNow!=now||basePlan!=planned{t.Fatal("admitted reconstruction plan differs")}
   t.Logf("MA1713 row pair=%d arm=%d rejected_reads=%d alloc=%d ns=%d exact_window_count=%d",pair,arm,attempts,b.TotalAlloc-a.TotalAlloc,elapsed.Nanoseconds(),total)
  }
 }
 l.exact("reconstruction budget unchanged")
}
