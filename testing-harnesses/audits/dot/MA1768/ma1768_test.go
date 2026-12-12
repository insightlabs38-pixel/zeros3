package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1768StatsBorrowedManifestRows(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 defer func(){smallObjectSegments=old;ma1768View=false}()
 for _,lane:=range []string{"json","binary","compact","small-compact"}{
  t.Run(lane,func(t *testing.T){
   smallObjectSegments=lane=="small-compact"
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   s.writeBinaryManifests=lane!="json"
   s.writeCompactManifests=lane=="compact"||lane=="small-compact"
   mustOK(t,s.CreateBucket("b"))
   size:=768<<10;n:=256
   if lane=="small-compact"{size=1024;n=1024}
   seed:=b5Text(618,size)
   var first []byte
   for i:=range n{
    body:=bytes.Clone(seed)
    copy(body[64+i*13%(size-96):],fmt.Sprintf("controlled edit %d",i))
    _,e:=s.PutObject("b",fmt.Sprintf("object-%04d",i),body,"application/octet-stream",nil);mustOK(t,e)
    if i==0{first=body}
   }
   v,e:=s.lookupObject("b","object-0000");mustOK(t,e)
   encoded,inline,e:=s.loadManifestBytesV(v.manifestUUID,v.manifestSHA256,nil);mustOK(t,e)
   if isBinaryManifest(encoded)!=(lane!="json"){t.Fatal("incorrect native format")}
   ma1768View=false
   want,e:=s.computeStats(statsScope{});mustOK(t,e)
   for pair:=range 7{for step:=range 2{
    arm:=(pair+step)%2;ma1768View=arm==1
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);ts:=time.Now()
    got,e:=s.computeStats(statsScope{})
    ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
    mustOK(t,e)
    if !reflect.DeepEqual(want,got){t.Fatal("native scoped stats changed")}
    t.Logf("MA1768 row lane=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d inline=%v objects=%d references=%d",lane,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,inline,n,got.LogicalChunkReferenceCount)
   }}
   h,signer:=newTestServerAndSignerFor(t,s)
   const uri="/b/object-0000"
   req:=httptest.NewRequest(http.MethodGet,uri,nil)
   req.Header.Set("Range","bytes=0-511")
   signTestRequest(t,req,signer,uri,"",nil,time.Now(),nil)
   response:=httptest.NewRecorder();h.ServeHTTP(response,req)
   if response.Code!=206||!bytes.Equal(response.Body.Bytes(),first[:512]){t.Fatal("signed retained object bytes differ")}
  })
 }
}
