package main

import (
 "fmt"
 "os"
 "reflect"
 "runtime/pprof"
 "testing"
 "time"
)

func TestMA1765AuthorityStorageProfile(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes=old,oldT}()
 for _,label:=range []string{"grouped","mixed"}{
  t.Run(label,func(t *testing.T){
   agWanted,agTargetBytes=label=="grouped",32<<10
   l:=newAuthLab(t);defer l.close()
   s:=l.s
   for i:=range 1024{
    if label=="mixed"&&i==384{agWanted=true}
    name:=fmt.Sprintf("profile/%04d",i)
    l.put(name,b5Text(uint64(72000+i),12<<10+(i%9)*2048))
    m:=l.man(name);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:name}))
    if i%5==0{mustOK(t,s.DeleteObject("b",name));delete(l.want,name)}
   }
   zero:=0
   p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e);mustOK(t,s.ApplyHistoryPrune(&p))
   want,e:=s.computeStats(statsScope{});mustOK(t,e)
   if want.Authority==nil||want.Authority.OrphanRecords<100{t.Fatal("native grouped status profile needs genuinely live and expired bodies")}
   f,e:=os.Create("../raw/"+label+".cpu.pprof");mustOK(t,e)
   var elapsed time.Duration
   func(){
    defer f.Close()
    mustOK(t,pprof.StartCPUProfile(f));defer pprof.StopCPUProfile()
    start:=time.Now()
    for i:=range 400 {
     got,e:=s.computeStats(statsScope{});mustOK(t,e)
     if i%100==0&&!reflect.DeepEqual(got,want){t.Fatal("stable report differed")}
    }
    elapsed=time.Since(start)
   }()
   t.Logf("MA1765 row fixture=%s repeats=400 ns=%d orphans=%d authority_record_bytes=%d",label,elapsed.Nanoseconds(),want.Authority.OrphanRecords,want.Authority.RecordFileBytes)
  })
 }
}
