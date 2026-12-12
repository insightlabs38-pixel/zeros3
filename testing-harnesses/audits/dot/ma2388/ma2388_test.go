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

func ma2388PackNames(s *Store)[]string{
 var names []string
 for _,p:=range s.packSnap().packs{if !p.open{names=append(names,p.label())}}
 slices.Sort(names);return names
}

func TestMA2388PhysicalSmallPackPlanner(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2386Mode.Store(0)
 for _,n:=range []int{64,512}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   dir:=t.TempDir();s:=b4OpenMaint(t,dir);mustOK(t,s.CreateBucket("b"))
   want:=map[string][]byte{}
   for j:=range n{
    for i:=range 2{df85Put(t,s,want,fmt.Sprintf("p%04d-%d",j,i),df85Random(2388+j*2+i,24<<10))}
    s.sealSegments()
   }
   if len(ma2388PackNames(s))<n{t.Fatal("fixture did not contain the intended small packs")}
   // Exercise same-clock restores separately from the normal timestamps.
   for _,ties:=range []bool{false,true}{
    if ties{
     at:=time.Unix(1_735_000_001,0)
     for _,p:=range s.packSnap().packs{if !p.open{mustOK(t,os.Chtimes(p.path,at,at))}}
    }
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    if !rr.OK(){t.Fatal("fixture liveness invalid")}
    st:=s.packSnap();var small []packUsage
    for _,u:=range packUsagesForState(st,rr.liveSet()){
     if u.tier==tierHot&&!st.packs[u.idx].open&&u.LiveRecords>0&&u.Size<archiveConsolidateBelow{small=append(small,u)}
    }
    if len(small)<n{t.Fatal("missing live small packs",len(small),n)}
    var base MaintReport;ma2386Mode.Store(0)
    per:=maintMergeSmall(st,small,nil,&base)
    if base.SmallMerged!=smallMergeFanIn||len(per)!=smallMergeFanIn{t.Fatal("no merge run selected")}
    for rep:=range 6{
     for a:=range 3{
      mode:=(a+rep)%3;ma2386Mode.Store(uint32(mode))
      var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
      cpu:=df72CPU()
      for range 6{
       var r MaintReport;got:=maintMergeSmall(st,small,nil,&r)
       if r.SmallMerged!=base.SmallMerged||!reflect.DeepEqual(got,per){t.Fatal("ordered physical plan changed",ties,mode)}
      }
      cpu=df72CPU()-cpu;runtime.ReadMemStats(&m1)
      t.Logf("MA2388 row n=%d tied=%t rep=%d mode=%d rounds=6 cpu=%d alloc=%d allocs=%d",n,ties,rep,mode,cpu,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs)
     }
    }
   }
   mustOK(t,s.Close())
   var final []string
   for _,mode:=range []uint32{0,1}{
    ma2386Mode.Store(mode)
    clone:=filepath.Join(t.TempDir(),"store");df83Copy(t,dir,clone)
    target:=b4OpenMaint(t,clone)
    opt:=df72TestOpts()
    rep:=df85Pass(t,target,opt)
    if rep.SmallMerged!=smallMergeFanIn||!rep.LiveSetOK{t.Fatalf("actual merge not exercised: %+v",rep)}
    after:=ma2388PackNames(target)
    if final==nil{final=after}else if !slices.Equal(after,final){t.Fatal("physical merge produced different packs")}
    for k,v:=range want{_,got,e:=target.GetObject("b",k);mustOK(t,e);if !slices.Equal(got,v){t.Fatal("physical merge damaged survivor",k)}}
    mustOK(t,target.Close());b4Verify(t,clone,want)
   }
  })
 }
}
