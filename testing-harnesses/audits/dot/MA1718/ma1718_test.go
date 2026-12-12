package main

import (
 "bytes"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA1718ReconEstimateAccounting(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 l:=b5Family(t);defer l.close()
 s:=l.s
 live:=b5Live(t,s)
 shas,e:=s.authFiles();mustOK(t,e)
 slices.SortFunc(shas,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
 var fam []*authRecord
 for _,sha:=range shas{
  r,e:=s.authLoad(sha);mustOK(t,e)
  if r!=nil&&(r.Form==authFormPin||r.Form==authFormDelta){fam=append(fam,r)}
 }
 f,e:=s.probeReconFamily(fam,live,reconMaxProbes);mustOK(t,e)
 if f==nil||len(f.probes)<32{t.Fatal("no native probe set")}
 order:=f.layout()
 for _,o:=range [][][32]byte{order,nil,order[1:],append(slices.Clone(order),order[0])}{
  a,b:=s.ma1718Incumbent(f,o);c,d:=s.reconEstimate(f,o)
  if a!=c||b!=d||a==0{t.Fatalf("planned/current windows differ %f %f %f %f",a,b,c,d)}
 }
 for pair:=range 9{
  for step:=range 2{
   arm:=(pair+step)%2
   fn:=s.ma1718Incumbent
   if arm==1{fn=s.reconEstimate}
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);start:=time.Now()
   var now,planned float64
   for range 24{now,planned=fn(f,order)}
   elapsed:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
   wantNow,wantPlan:=s.ma1718Incumbent(f,order)
   if now!=wantNow||planned!=wantPlan{t.Fatal("native estimator changed")}
   t.Logf("MA1718 row pair=%d arm=%d ns=%d alloc=%d count=%d probes=%d pieces=%d",pair,arm,elapsed,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(f.probes),len(f.pieces))
  }
 }
 l.exact("reconstruction accounting unchanged")
}
