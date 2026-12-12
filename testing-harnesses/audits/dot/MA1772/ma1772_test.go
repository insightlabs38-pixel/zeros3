package main

import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "net/url"
 "os"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func TestMA1772ScopedStatsWithMixedManifestWidths(t *testing.T) {
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 old:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=old}()
 wide,e:=os.ReadFile("../tmp/ssa.tar");mustOK(t,e)
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 s.writeBinaryManifests=true;s.writeCompactManifests=true
 mustOK(t,s.CreateBucket("large"));mustOK(t,s.CreateBucket("tiny"))
 zipped:=bytes.Clone(wide)
 for i:=range 16 {
  key:=fmt.Sprintf("cohort-%02d.tar",i)
  for v:=range 2{
   pos:=640+(i*27589+v*105907)%(len(zipped)-1024)
   copy(zipped[pos:],fmt.Sprintf("cohort %d version %d",i,v))
   _,e:=s.PutObject("large",key,zipped,"application/x-tar",nil);mustOK(t,e)
  }
 }
 s.writeBinaryManifests=false // exercise canonical JSON in the same stats report
 for i:=range 512 {
  name:=fmt.Sprintf("small-%04d",i)
  _,e:=s.PutObject("tiny",name,b5Text(uint64(i+500),1536+i%2048),"application/octet-stream",nil);mustOK(t,e)
 }
 id,e:=s.CreateMultipartUpload("tiny","active-upload","application/octet-stream",nil);mustOK(t,e)
 h,signer:=newTestServerAndSignerFor(t,s)
 const uploadURI="/tiny/active-upload"
 query:="partNumber=1&uploadId="+url.QueryEscape(id)
 part:=b5Text(7100,256<<10)
 req:=httptest.NewRequest(http.MethodPut,uploadURI+"?"+query,bytes.NewReader(part))
 signTestRequest(t,req,signer,uploadURI,query,part,time.Now(),nil)
 response:=httptest.NewRecorder();h.ServeHTTP(response,req)
 if response.Code!=200{t.Fatalf("native signed part setup failed: %d",response.Code)}
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 if !rr.OK()||rr.HistoricalRootCount<16||rr.MultipartRootCount!=1{t.Fatalf("missing normal history or multipart roots: %d/%d",rr.HistoricalRootCount,rr.MultipartRootCount)}
 for _,sel:=range []statsScope{{},{bucket:"large",prefix:"cohort-"},{bucket:"tiny"}}{
  want,e:=s.computeStatsLayout(sel,false);mustOK(t,e)
  for pair:=range 7{for step:=range 2{
   arm:=(pair+step)%2
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);at:=time.Now()
   got,e:=s.computeStatsLayout(sel,arm==1)
   ns:=time.Since(at).Nanoseconds();runtime.ReadMemStats(&b);mustOK(t,e)
   if !reflect.DeepEqual(want,got){t.Fatal("scoped native full storage report differs")}
   t.Logf("MA1772 row scope=%s pair=%d arm=%d ns=%d alloc=%d allocations=%d hist=%d active_parts=%d",sel.bucket+"_",pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,rr.HistoricalRootCount,rr.MultipartRootCount)
  }}
 }
 const readURI="/large/cohort-15.tar"
 q:=httptest.NewRequest(http.MethodGet,readURI,nil)
 q.Header.Set("Range","bytes=0-511")
 signTestRequest(t,q,signer,readURI,"",nil,time.Now(),nil)
 w:=httptest.NewRecorder();h.ServeHTTP(w,q)
 if w.Code!=206||!bytes.Equal(w.Body.Bytes(),wide[:512]){t.Fatal("signed wide stored range differs")}
}
