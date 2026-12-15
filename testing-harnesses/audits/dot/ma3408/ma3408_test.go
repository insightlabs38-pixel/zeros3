package main

import (
 "bytes"
 "encoding/binary"
 "net/http"
 "testing"
)

func TestMA3408NegotiationWire(t *testing.T){
 useLooseLayout(t,"fixture retains physical representation controls")
 fx:=newBulkTestFixture(t);node:=fx.node(t)
 present:=fx.all()
 for _,size:=range []int{0,1,17,maxBulkRecords-len(present)-1}{
    missing:=make([]syncChunkDescriptor,size)
    for i:=range missing {
       missing[i]=bulkTestDesc(binary.BigEndian.AppendUint64([]byte("ma3408-absent"),uint64(i)))
    }
    requests:=append(append([]syncChunkDescriptor(nil),present...),missing...)
    if len(requests)>=maxBulkRecords{t.Fatal("fixture exceeds negotiated cap")}
    requests=append(requests,requests[0]) // duplicate must not alter order
    req,err:=encodeBulkDescriptors(bulkKindNegotiate,requests);mustOK(t,err)
    expect,err:=encodeBulkDescriptors(bulkKindMissing,missing);mustOK(t,err)
    status,reply:=rawBulkPost(t,node.cfg,zeros3BulkNegotiatePath,req)
    if status!=http.StatusOK||!bytes.Equal(reply,expect){t.Fatalf("size %d: status %d wire %d want %d",size,status,len(reply),len(expect))}
 }
 t.Log("MA3408 exact signed reply: empty, one, sparse, and near max request")
}
