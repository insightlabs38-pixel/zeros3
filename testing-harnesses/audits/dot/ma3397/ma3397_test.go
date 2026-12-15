package main

import(
 "bytes"
 "encoding/binary"
 "fmt"
 "net/http"
 "runtime"
 "testing"
 "time"
)

func TestMA3397SignedServerPrice(t *testing.T){
 useLooseLayout(t,"fixture includes loose and packed CAS controls")
 p:=newBulkTestFixture(t)
 node:=p.node(t)
 n:=4096
 if testing.Short(){n=512}
 present:=make([]syncChunkDescriptor,n)
 absent:=make([]syncChunkDescriptor,n)
 batch:=p.store.newCASBatch()
 for i:=0;i<n;i++{
    buf:=binary.BigEndian.AppendUint64([]byte("ma3397-present"),uint64(i))
    _,e:=batch.Add(buf);mustOK(t,e)
    present[i]=bulkTestDesc(buf)
    absent[i]=bulkTestDesc(binary.BigEndian.AppendUint64([]byte("ma3397-absent"),uint64(i)))
 }
 mustOK(t,batch.Flush())
 for _,miss:=range []int{0,1,n/8,n}{
   rows:=append(append([]syncChunkDescriptor(nil),present[:n-miss]...),absent[:miss]...)
   expected,e:=encodeBulkDescriptors(bulkKindMissing,absent[:miss]);mustOK(t,e)
   req,e:=encodeBulkDescriptors(bulkKindNegotiate,rows);mustOK(t,e)
   for round:=0;round<5;round++ {
      for visit:=0;visit<4;visit++ {
        arm:=int32((round+visit)%4)
        ma3397BulkModes.Store(arm)
        runtime.GC()
        var before,after runtime.MemStats
        runtime.ReadMemStats(&before)
        start:=time.Now()
        for i:=0;i<4;i++ {
          code,body:=rawBulkPost(t,node.cfg,zeros3BulkNegotiatePath,req)
          if code!=http.StatusOK||!bytes.Equal(body,expected){t.Fatalf("reply mismatch misses=%d mode=%d status=%d",miss,arm,code)}
        }
        dt:=time.Since(start)
        runtime.ReadMemStats(&after)
        t.Logf("MA3397 n=%d miss=%d round=%d mode=%d ns=%d B=%d allocs=%d",n,miss,round,arm,dt.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
      }
   }
 }
 ma3397BulkModes.Store(0)
 t.Log("MA3397 exact: real signed response bytes under all miss densities and encoder/decoder combinations")
}
