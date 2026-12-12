package main

import (
 "bytes"
 "runtime"
 "reflect"
 "fmt"
 "os"
 "slices"
 "testing"
 "time"
)

func TestMA1725ReconstructionRecordReuse(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 l:=newAuthLab(t);defer l.close()
 oldMin,oldSize:=authWindowMin,authWindowSize
 authWindowMin,authWindowSize=1<<20,256<<10
 defer func(){authWindowMin,authWindowSize=oldMin,oldSize}()
 for i:=range 3{
    body,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d-file0",i));mustOK(t,e)
    l.put(fmt.Sprintf("k/v%d",i),body)
 }
 l.reclaim()
 if r:=l.migrate(AuthPolicy{MaxDepth:2,MaxBases:1,MinSaving:0.05,AllowDelta:true});r.Admitted<2{t.Fatal("holdout did not migrate authority deltas")}
 l.reclaim()

 l.close()
 b5Repack(t,l.dir,repackOptions{BlockLog:15})
 l.open()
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
 wantA,wantB:=s.reconEstimate(f,order)
 defer func(){ma1721Reuse=0}()
 for pair:=range 7{
  for step:=range 3{
   arm:=(pair+step)%3
   ma1721Reuse=arm
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);start:=time.Now()
   g,e:=s.probeReconFamily(fam,live,reconMaxProbes)
   ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if g==nil||!reflect.DeepEqual(f.probes,g.probes)||!slices.Equal(order,g.layout()){t.Fatal("native requested piece order changed")}
   n,d:=g.crossCluster();ca,cb:=s.reconEstimate(g,order)
   if n!=wantN||d!=wantD||ca!=wantA||cb!=wantB{t.Fatal("co-access estimate changed")}
   t.Logf("MA1725 row pair=%d arm=%d ns=%d alloc=%d count=%d probes=%d",pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(g.probes))
  }
 }
 l.exact("reconstruction accounting unchanged")
}
