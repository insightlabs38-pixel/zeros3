package main

import (
 "bytes"
 "slices"
 "testing"
)
func TestMA1714ReserveExactFamilyBudget(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 l:=b5Family(t);defer l.close()
 s:=l.s
 live:=b5Live(t,s)
 shas,e:=s.authFiles();mustOK(t,e)
 slices.SortFunc(shas,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})
 var fam []*authRecord
 total,deltas:=0,0
 for _,sha:=range shas{
  r,e:=s.authLoad(sha);mustOK(t,e)
  if r!=nil&&(r.Form==authFormPin||r.Form==authFormDelta){
   fam=append(fam,r)
   if r.Form==authFormDelta{total+=reconProbeCount(r.Size);deltas++}
  }
 }
 if deltas<2{t.Fatal("fixture must have multiple admitted deltas")}
 no,e:=s.probeReconFamily(fam,live,total-1);mustOK(t,e)
 if no!=nil{t.Fatal("family exceeded the budget")}
 a,e:=s.probeReconFamily(fam,live,total);mustOK(t,e)
 b,e:=s.probeReconFamily(fam,live,total+1);mustOK(t,e)
 if a==nil||b==nil||len(a.probes)!=total||len(b.probes)!=total||!slices.Equal(a.layout(),b.layout()){t.Fatal("allowed body windows or layout changed")}
 l.exact("reconstruction planner budget with real replay")
}
