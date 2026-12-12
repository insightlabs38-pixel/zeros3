package main

import (
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA1747NativeGroupInventory(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes,ma1747Inventory=old,oldT,0}()
 for _,mixed:=range []bool{false,true}{
  t.Run(fmt.Sprintf("mixed=%v",mixed),func(t *testing.T){
   // Legacy phase is deliberately only needed for the mixed control.
   agWanted,agTargetBytes=!mixed,8<<10
   l:=newAuthLab(t);defer l.close()
   var group []string
   for i:=range 144{
    if mixed&&i==48{agWanted=true}
    name:=fmt.Sprintf("i/%04d",i)
    l.put(name,b5Text(uint64(500+i),64<<10))
    _,m,e:=l.s.HeadObject("b",name);mustOK(t,e)
    d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,l.s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:name}))
    if agWanted{group=append(group,name)}
   }
   for stage:=range 2{
    ma1747Inventory=0
    want,e:=l.s.authFiles();mustOK(t,e)
    live,decided,e:=l.s.agLive();mustOK(t,e)
    legacy,e:=l.s.authLegacyFiles();mustOK(t,e)
    if len(live)==0 || (mixed&&len(legacy)==0) || (stage==1&&len(live)>=len(decided)){t.Fatal("required native group/legacy/retirement lane was not exercised")}
    for pair:=range 9{for step:=range 3{
     arm:=(pair+step)%3
     ma1747Inventory=arm
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);ts:=time.Now()
     got,e:=l.s.authFiles()
     ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !slices.Equal(got,want){t.Fatal("ordered native inventory differs")}
     t.Logf("MA1747 row mixed=%v stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d files=%d grouped=%d decisions=%d legacy=%d",mixed,stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(got),len(live),len(decided),len(legacy))
    }}
    if stage==0{
     ma1747Inventory=0
     for _,name:=range group[:len(group)*3/4]{
      _,m,e:=l.s.HeadObject("b",name);mustOK(t,e)
      d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
      mustOK(t,l.s.DeleteObject("b",name))
      delete(l.want,name)
      mustOK(t,l.s.authRetire(d))
     }
    }
    l.exact("surviving pins")
   }
  })
 }
}
