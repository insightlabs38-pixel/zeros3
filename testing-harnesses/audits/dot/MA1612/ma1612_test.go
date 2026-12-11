package main
import("encoding/xml";"net/http";"net/http/httptest";"net/url";"strconv";"strings";"testing";"time")
func TestMA1612PartPagesAfterRestart(t *testing.T){
 dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 id,e:=s.CreateMultipartUpload("b","upload","application/octet-stream",nil);mustOK(t,e)
 for n:=1;n<=2200;n++{_,e=s.UploadPart("b","upload",id,n,[]byte("original shared part"));mustOK(t,e)}
 _,e=s.UploadPart("b","upload",id,10000,[]byte("last legal part"));mustOK(t,e)
 replacement,e:=s.UploadPart("b","upload",id,1000,[]byte("replaced the exact same part number"));mustOK(t,e)
 mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 up,e:=s.ListParts("b","upload",id);mustOK(t,e)
 if len(up)!=2201||up[999].etag!=replacement{t.Fatal("restart fixture did not preserve replacements")}
 handler,signer:=newTestServerAndSignerFor(t,s)
 for _,q:=range []struct{marker,limit int}{{0,1000},{999,1000},{2075,16},{2150,1000},{9999,1000},{10000,1000},{0,0}}{
  var want []*multipartPart
  for _,p:=range up{if p.partNumber>q.marker{want=append(want,p)}}
  truncated:=len(want)>q.limit&&q.limit>0
  if len(want)>q.limit{want=want[:q.limit]}
  next:=0;if truncated{next=want[len(want)-1].partNumber}
  path,args:="/b/upload",url.Values{"uploadId":{id},"max-parts":{strconv.Itoa(q.limit)},"part-number-marker":{strconv.Itoa(q.marker)}}.Encode()
  req:=httptest.NewRequest(http.MethodGet,path+"?"+args,nil);signTestRequest(t,req,signer,path,args,nil,time.Now(),nil)
  w:=httptest.NewRecorder();handler.ServeHTTP(w,req)
  if w.Code!=http.StatusOK{t.Fatalf("signed list failed %d: %s",w.Code,w.Body.String())}
  var p listPartsResult;mustOK(t,xml.Unmarshal(w.Body.Bytes(),&p))
  if p.IsTruncated!=truncated||p.NextPartNumberMarker!=next||len(p.Part)!=len(want){t.Fatalf("marker or count changed: %+v",q)}
  for i,x:=range p.Part{
   if x.PartNumber!=want[i].partNumber||strings.Trim(x.ETag,"\"")!=want[i].etag||x.Size!=want[i].size{
    t.Fatal("part differs",q,i,x)
   }
  }
 }
 t.Logf("MA1612 exact signed=7 restart_parts=%d replacements=1",len(up))
}
