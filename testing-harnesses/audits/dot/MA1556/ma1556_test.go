package main

import (
 "bytes"
 "fmt"
 "sync"
 "testing"
)
func TestMA1556DiskWriteExact(t *testing.T){
 old:=remotePageBytes;defer func(){remotePageBytes=old;ma1556UsePool=false}()
 for _,width:=range []int64{16<<10,32<<10}{
  remotePageBytes=width
  for arm:=range 2{
   ma1556UsePool=arm==1
   stat:=&remoteStats{}
   c:=openRemoteDiskCache(t.TempDir(),32<<20,stat)
   if c==nil{t.Fatal("expected local disk cache")}
   var wg sync.WaitGroup
   for worker:=range 4{
    wg.Add(1)
    go func(w int){
     defer wg.Done()
     for j:=range 16{
      idx:=int64(w*16+j)
      payload:=b4Body(15561+int(idx),int(width))
      if j==15{payload=payload[:int(width)-1717]}
      c.put("fixture",idx,payload)
      got,ok:=c.get("fixture",idx,len(payload))
      if !ok||!bytes.Equal(got,payload){t.Errorf("disk payload differs at %d len=%d",idx,len(payload));return}
     }
    }(worker)
   }
   wg.Wait()
   if stat.DiskWrites.Load()!=64||stat.DiskHits.Load()!=64{t.Fatal("storage counters differ",stat.DiskWrites.Load(),stat.DiskHits.Load())}
   t.Logf("MA1556 exact width=%d arm=%d writes=64 hits=64",width,arm)
   c.close()
  }
 }
}
func BenchmarkMA1556WriteDiskPage(b *testing.B){
 old:=remotePageBytes;defer func(){remotePageBytes=old;ma1556UsePool=false}()
 for _,width:=range []int64{16<<10,32<<10}{
  remotePageBytes=width
  data:=b4Body(15562,int(width))
  for pair:=range 3{for j:=range 2{
   arm:=(pair+j)%2
   b.Run(fmt.Sprintf("%d/%d/%d",width,pair,arm),func(b *testing.B){
    ma1556UsePool=arm==1
    stat:=&remoteStats{}
    c:=openRemoteDiskCache(b.TempDir(),32<<20,stat)
    if c==nil{b.Fatal("expected disk cache")}
    defer c.close()
    for j:=range 64{c.put("fixture",int64(j),data)}
    b.ReportAllocs()
    i:=int64(0);before:=stat.DiskWrites.Load()
    for b.Loop(){c.put("fixture",i%64,data);i++}
    if stat.DiskWrites.Load()-before!=i{b.Fatal("page writes were skipped",i,stat.DiskWrites.Load()-before)}
   })
  }}
 }
}
