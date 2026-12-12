//go:build linux

package main

import (
 "fmt"
 "crypto/sha256"
 "os"
 "runtime"
 "testing"
)

func TestMA2307StagedFooterCRC(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2307UseVerified.Store(false)
 objs:=df83Workload(t,"json",2307)
 for _,lc:=range []struct{name string;n int;v1 bool}{{"tiny-v2",31,false},{"large-v1",16384,true},{"large-v2",16384,false}}{
  t.Run(lc.name,func(t *testing.T){
   if lc.v1{t.Setenv("ZEROS3_PACK_FORMAT","1")}
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   b,e:=s.newPackBuilder(tierHot,nil,lc.n);mustOK(t,e)
   for _,o:=range objs[:lc.n]{b.Add(sha256.Sum256(o.body),o.body)}
   path,rows,e:=b.Finish();mustOK(t,e);defer os.Remove(path)
   ma2307UseVerified.Store(false)
   stock,e:=verifyPackStaged(path,rows,b.sum,true);mustOK(t,e)
   for _,records:=range []bool{false,true}{
    t.Run(fmt.Sprintf("records-%t",records),func(t *testing.T){
     for rep:=range 6{for arm:=range 3{
      mode:=(rep+arm)%3;ma2307UseVerified.Store(mode==1)
      runtime.GC()
      var before,after runtime.MemStats;runtime.ReadMemStats(&before)
      t0:=df72CPU()
      got,e:=verifyPackStaged(path,rows,b.sum,records)
      cpu:=df72CPU()-t0;runtime.ReadMemStats(&after)
      mustOK(t,e)
      if got.id!=stock.id||got.size!=stock.size||got.records!=stock.records{t.Fatal("exact staged verification changed identity")}
      t.Logf("MA2307 row lane=%s records=%t rep=%d mode=%d id=%s size=%d cpu=%d alloc=%d",lc.name,records,rep,mode,got.id,got.size,cpu,after.TotalAlloc-before.TotalAlloc)
     }}
    })
   }
  })
 }
}
