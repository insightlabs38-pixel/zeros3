package main
import (
 "bytes"
 "context"
 "encoding/binary"
 "fmt"
 "slices"
 "strings"
 "testing"
)
func TestMA3431SignedBinaryIdentity(t *testing.T){
 useLooseLayout(t,"measure real signed bulk fetch independently of segment scans")
 p:=newBulkTestFixture(t);node:=p.node(t)
 const n=4096
 var descs []syncChunkDescriptor
 var payload [][]byte
 batch:=p.store.newCASBatch()
 for i:=0;i<n;i++{
   data:=binary.BigEndian.AppendUint64([]byte("ma3431 signed bulk reply"),uint64(i))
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
   verified:=0
   var keep bytes.Buffer
   mustOK(t,fetchBulkChunks(context.Background(),node.cfg,rows,func(i int,data []byte)error{
       if !bytes.Equal(data,payload[i]){return fmt.Errorf("record %d differs",i)}
       verified++;return nil
   },&keep))
   if verified!=n||!bytes.Equal(keep.Bytes(),bulkTestFrame(payload...)){t.Fatal("verified response differed from exact protocol frame")}
 }
 t.Log("MA3431 exact: actual signed responses, digest case variants and byte-equal request")
}
