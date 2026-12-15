package main

import (
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)
var ma3892Mode int

func TestMA3892WindowPricing(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 defer func(){ma3892Mode=0}()
 lab:=b5Family(t);s:=lab.s
 r,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !r.OK(){t.Fatal("underlying reach")}
 _,e=s.compactLive(r.liveSet(),compactOptions{TargetBytes:1<<20,MinBytes:1});mustOK(t,e)
 live:=b5Live(t,s)
 files,e:=s.authFiles();mustOK(t,e)
 var family []*authRecord
 for _,id:=range files{rec,e:=s.authLoad(id);mustOK(t,e);if rec!=nil {family=append(family,rec)}}
 f,e:=s.probeReconFamily(family,live,reconMaxProbes);mustOK(t,e)
 if f==nil||len(f.probes)==0{t.Fatal("missing real packed family")}
 stock,e:=s.planRecon(live,true);mustOK(t,e)
 all:=f.layout()
 w0,w1:=s.reconEstimate(f,all)
 if w0<=0||w1<=0{t.Fatal("native packed window pricing missing")}
 for a:=1;a<4;a++{
   ma3892Mode=a
   q,e:=s.planRecon(live,true);mustOK(t,e)
   if !reflect.DeepEqual(stock,q){t.Fatal("native family plan changed")}
 }
 old:=slices.Clone(f.probes)
 for i:=range 4096{
  if i%109==0{f.probes=append(f.probes,nil);continue}
  got:=slices.Clone(old[i%len(old)])
  if i%19==0{got=append(got,[32]byte{1,2,3,4});got=append(got,got...)}
  f.probes=append(f.probes,got)
 }
 for _,order:=range [][][32]byte{all,all[:len(all)/2]}{
   ma3892Mode=0;w0,w1=s.reconEstimate(f,order)
   reps:=7;if testRace {reps=1}
   for j:=range reps{
     for i:=range 4{
      a:=(i+j)%4;ma3892Mode=a
      var x,y runtime.MemStats
      runtime.ReadMemStats(&x);start:=time.Now()
      n,p:=s.reconEstimate(f,order)
      ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&y)
      if n!=w0||p!=w1{t.Fatal("window accounting changed")}
      t.Logf("MA3892 price probes=%d pieces=%d round=%d arm=%d ns=%d alloc=%d mallocs=%d",len(f.probes),len(order),j,a,ns,y.TotalAlloc-x.TotalAlloc,y.Mallocs-x.Mallocs)
     }
   }
 }
 lab.exact("native estimator candidate")
 t.Log("MA3892 exact: packed family plan and repeated window counts preserved")
}
