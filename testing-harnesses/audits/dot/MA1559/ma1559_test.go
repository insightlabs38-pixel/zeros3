package main

import (
 "bytes"
 "sync"
 "testing"
)
func TestMA1559DiskWriteExact(t *testing.T){
 old:=remotePageBytes;defer func(){remotePageBytes=old}()
 for _,width:=range []int64{16<<10,32<<10}{
  remotePageBytes=width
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
      payload:=b4Body(15591+int(idx),int(width))
      if j==15{payload=payload[:int(width)-1717]}
      c.put("fixture",idx,payload)
      got,ok:=c.get("fixture",idx,len(payload))
      if !ok||!bytes.Equal(got,payload){t.Errorf("disk payload differs at %d len=%d",idx,len(payload));return}
     }
    }(worker)
   }
   wg.Wait()
   if stat.DiskWrites.Load()!=64||stat.DiskHits.Load()!=64{t.Fatal("storage counters differ",stat.DiskWrites.Load(),stat.DiskHits.Load())}
   t.Logf("MA1559 exact width=%d writes=64 hits=64",width)
   c.close()
 }
}
