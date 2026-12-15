package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "runtime"
 "testing"
 "time"
)

func TestMA3384OwnedComponentPrice(t *testing.T){
 useProductionLayout(t)
 df56Writer(t,true)
 // Inputs are created before each measurement so this measures only the
 // sink's avoidable copies. Signed import paths are qualified separately.
 for _,length:=range []int{1<<15,componentSegMax,componentSegMax+1}{
   n:=16
   if testing.Short(){n=8}
   body:=make([][]byte,n)
   sums:=make([][32]byte,n)
   for i:=range body{body[i]=genRandomBytes(int64(338400+i),length);sums[i]=sha256.Sum256(body[i])}
   for r:=0;r<4;r++ {
     for _,owned:=range []bool{r%2!=0,r%2==0}{
       ma3384Owned.Store(owned)
       d:=t.TempDir()
       s,e:=OpenStore(d);mustOK(t,e)
       k:=s.newComponentSink()
       if k.seg==nil{t.Fatal("segment lane unavailable")}
       runtime.GC()
       var before,after runtime.MemStats
       runtime.ReadMemStats(&before)
       start:=time.Now()
       for i,v:=range body{
          mustOK(t,k.add(sums[i],v))
          if i%3==0 {mustOK(t,k.add(sums[i],v))}
       }
       mustOK(t,k.Flush())
       elapsed:=time.Since(start)
       runtime.ReadMemStats(&after)
       k.Abort()
       s.Close()
       s,e=OpenStore(d);mustOK(t,e)
       for i,want:=range body{
          got,e:=s.casRead(sums[i]);mustOK(t,e)
          if !bytes.Equal(got,want){t.Fatalf("readback length=%d component=%d",length,i)}
       }
       s.Close()
       t.Logf("MA3384 length=%d count=%d round=%d owned=%t ns=%d bytes=%d",length,n,r,owned,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
     }
   }
 }
 ma3384Owned.Store(false)
 t.Log("MA3384 exact readbacks after close/reopen for segment, duplicate, and above-limit loose controls")
}
func TestMA3384SignedImport(t *testing.T){
 for _,owned:=range []bool{false,true}{
  t.Run(fmt.Sprintf("owned=%t",owned),func(t *testing.T){
    ma3384Owned.Store(owned);defer ma3384Owned.Store(false)
    TestDF105ImportOneBarrier(t)
    TestDF105ImportFaults(t)
  })
 }
 t.Log("MA3384 exact signed imports: durability, native fault responses, and idempotent restart")
}
