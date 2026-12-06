package main

import(
 "bytes"
 "fmt"
 "sync"
 "testing"
)

func TestMA134HandleChurn(t *testing.T){
 old:=remoteDiskOpenFiles
 remoteDiskOpenFiles=4
 t.Cleanup(func(){remoteDiskOpenFiles=old})
 stats:=&remoteStats{}
 c:=openRemoteDiskCache(t.TempDir(),16<<20,stats)
 c.regionPages=2;defer c.close()
 name:=remoteDiskName("fixture","bundle","identity")
 var wg sync.WaitGroup
 payload:=func(k int)[]byte{return bytes.Repeat([]byte{byte(k),byte(k*13)},int(remotePageBytes)/2)}
 for j:=range 6{
  wg.Add(1)
  go func(){
   defer wg.Done()
   for i:=range 32{
    slot:=j*32+i
    data:=payload(slot)
    c.put(name,int64(slot),data)
    if got,ok:=c.get(name,int64(slot),len(data));ok&&!bytes.Equal(got,data){t.Errorf("cache returned another slot for %d",slot)}
   }
  }()
 }
 wg.Wait()
 seen:=0
 for slot:=range 192{
  data:=payload(slot)
  if got,ok:=c.get(name,int64(slot),len(data));ok{if !bytes.Equal(got,data){t.Fatal("wrong immutable page",slot)};seen++}
 }
 c.mu.Lock(); open:=c.open;c.mu.Unlock()
 if open>4||seen==0||stats.DiskWrites.Load()==0{t.Fatal("descriptor or cache progress",open,seen,stats.DiskWrites.Load())}
 fmt.Printf("MA134_HANDLE\t%d\t%d\t%d\n",open,seen,stats.DiskWrites.Load())
}
