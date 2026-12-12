package main

import (
 "bytes"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA1717ReconstructionAnchorAccounting(t *testing.T){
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
 wantN,wantD:=f.crossCluster()
 if wantD==0{t.Fatal("fixture has no shared base requests")}
 defer func(){ma1717CountDuringProbe=false}()
 for pair:=range 7{
  for step:=range 2{
   arm:=(pair+step)%2
   ma1717CountDuringProbe=arm==1
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);start:=time.Now()
   g,e:=s.probeReconFamily(fam,live,reconMaxProbes)
   var n,d int
   if g!=nil {
    if arm==0{n,d=g.crossCluster()}else{n,d=g.ma1717CrossN,g.ma1717CrossD}
   }
   ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if g==nil||len(g.probes)!=len(f.probes)||n!=wantN||d!=wantD||!slices.Equal(order,g.layout()){t.Fatal("co-access accounting or order changed")}
   t.Logf("MA1717 row pair=%d arm=%d ns=%d alloc=%d count=%d numerator=%d denominator=%d",pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,n,d)
  }
 }
 l.exact("reconstruction accounting unchanged")
}
