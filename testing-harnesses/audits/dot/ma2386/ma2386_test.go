//go:build linux

package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestMA2386QuietPackSelection(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2386Mode.Store(0)
 for _,n:=range []int{32,512,4096}{
  for _,style:=range []string{"time-sorted","timestamp-ties-and-missing"}{
   t.Run(fmt.Sprintf("%d/%s",n,style),func(t *testing.T){
    dir:=t.TempDir();p:=&packState{}
    var cand,sel []packUsage
    then:=time.Unix(1_725_000_000,0)
    for i:=range n{
     path:=filepath.Join(dir,fmt.Sprintf("p%05d",n-i));label:=fmt.Sprintf("id%05d",(i*7103)%n)
     if style!="timestamp-ties-and-missing"||i%17!=0{
      mustOK(t,os.WriteFile(path,nil,0644))
      tick:=i
      if style=="timestamp-ties-and-missing"{tick=i/11}
      at:=then.Add(time.Duration(tick)*time.Millisecond)
      mustOK(t,os.Chtimes(path,at,at))
     }
     t0:=tierHot
     if i%11==1&&style=="timestamp-ties-and-missing"{t0=tierWarm} // generic helper retains tier order
     u:=packUsage{idx:int32(i),tier:t0,ID:label,Size:int64(8192+i*773%(900<<10)),Reclaimable:int64(i%1024),LiveRecords:1}
     p.packs=append(p.packs,packInfo{id:label,path:path,tier:t0,size:u.Size})
     cand=append(cand,u)
     if i%13==3{sel=append(sel,u)}
    }
    var base MaintReport
    ma2386Mode.Store(0)
    want:=maintMergeSmall(p,cand,slices.Clip(slices.Clone(sel)),&base)
    if len(want)<=len(sel){t.Fatal("fixture produced no merge")}
    for rep:=range 5{
     for arm:=range 4{
      m:=(rep+arm)%4
      ma2386Mode.Store(uint32(m))
      var a,b runtime.MemStats;runtime.ReadMemStats(&a)
      t0:=df72CPU()
      const rounds=4
      for range rounds{
       var r MaintReport
       got:=maintMergeSmall(p,cand,slices.Clip(slices.Clone(sel)),&r)
       if r.SmallMerged!=base.SmallMerged||!reflect.DeepEqual(got,want){t.Fatal("merge choices, order or prices changed",style,m)}
      }
      cpu:=df72CPU()-t0;runtime.ReadMemStats(&b)
      t.Logf("MA2386 row style=%s n=%d rep=%d mode=%d rounds=%d selected=%d cpu=%d alloc=%d allocs=%d",style,n,rep,m,rounds,len(want)-len(sel),cpu,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
     }
    }
   })
  }
 }
}
