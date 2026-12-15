package main
import (
 "bytes"
 "context"
 "encoding/binary"
 "fmt"
 "os"
 "runtime"
 "slices"
 "strings"
 "testing"
 "time"
)
func TestMA3427SignedRequestDigestPrice(t *testing.T){
 useLooseLayout(t,"measure real signed bulk fetch independently of segment scans")
 defer ma3427BulkReadMode.Store(0)
 p:=newBulkTestFixture(t);node:=p.node(t)
 n:=4096;if os.Getenv("MA3427_RACE")=="1"{n=512}
 var descs []syncChunkDescriptor
 var payload [][]byte
 batch:=p.store.newCASBatch()
 for i:=0;i<n;i++{
   data:=binary.BigEndian.AppendUint64([]byte("ma3427 signed bulk reply"),uint64(i))
   _,e:=batch.Add(data);mustOK(t,e)
   descs=append(descs,bulkTestDesc(data));payload=append(payload,data)
 }
 mustOK(t,batch.Flush())
 for _,mixed:=range []bool{false,true}{
   rows:=slices.Clone(descs)
   if mixed{for i:=range rows{if i%2==0{rows[i].SHA256=strings.ToUpper(rows[i].SHA256)}}}
   request,e:=encodeBulkDescriptors(bulkKindFetch,rows);mustOK(t,e)
   canonical,e:=encodeBulkDescriptors(bulkKindFetch,descs);mustOK(t,e)
   if !bytes.Equal(request,canonical){t.Fatal("request normalization changed")}
   for round:=0;round<5;round++{
    for _,offset:=range []int{0,1,3,2}{
     m:=(round+offset)%4;ma3427BulkReadMode.Store(int32(m))
     runtime.GC()
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a);begin:=time.Now()
     verified:=0
     for j:=0;j<3;j++{
       mustOK(t,fetchBulkChunks(context.Background(),node.cfg,rows,func(i int,data []byte)error{
          if !bytes.Equal(data,payload[i]){return fmt.Errorf("record %d differs",i)}
          verified++;return nil
       },nil))
     }
     ns:=time.Since(begin).Nanoseconds();runtime.ReadMemStats(&b)
     if verified!=3*n{t.Fatal("wrong response record count")}
     t.Logf("MA3427 price rows=%d mixed=%t round=%d mode=%d frames=3 ns=%d bytes=%d allocs=%d",n,mixed,round,m,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
 }
 t.Log("MA3427 exact: actual signed responses, digest case variants and byte-equal request")
}
func TestMA3427ExactBulkControls(t *testing.T){
 ma3427BulkReadMode.Store(3);defer ma3427BulkReadMode.Store(0)
 t.Run("defensive-response-checks",TestBulkFetch_ClientRejectsDishonestResponses)
 t.Run("frame-errors",TestBulkFraming_RejectsMalformedFrames)
 t.Run("frame-boundaries",TestBulkFraming_BoundaryBatchesParse)
 t.Run("bulk-replicate",TestBulkReplicate_NewToNewUsesBulkAndCollapsesRequests)
 t.Run("bulk-repair",TestBulkRepair_PartialSuccessSurvivesBatchFailure)
 t.Log("MA3427 exact: response validation, replication and partial repair")
}
