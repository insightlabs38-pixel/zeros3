package main
import (
 "bytes"
 "encoding/xml"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "strconv"
 "testing"
 "time"
)
func TestMA2444SignedBoundedGrouped(t *testing.T){
 ma2417Modern.Store(true);defer ma2417Modern.Store(false)
 defer ma2444GroupMode.Store(false)
 for _,row:=range []struct{name string;groups,limit int;marker string;mix bool}{
  {"dense",32,16,"",false},
  {"mid",1133,100,"",true},
  {"nearly-unique",32768,1000,"",true},
  {"late-small",32768,100,"root/29000/29000",true},
 }{
  t.Run(row.name,func(t *testing.T){
   srv,signer:=newTestServerAndSigner(t)
   ts:=httptest.NewServer(srv);defer ts.Close()
   client:=ts.Client()
   mustOK(t,doCreateBucket(t,client,ts.URL,signer,"b"))
   s:=srv.store
   s.mu.Lock()
   for i:=range 32768{
    uid:=fmt.Sprintf("id-%06d",i)
    k:=fmt.Sprintf("root/%05d/%05d",i%row.groups,i)
    if row.mix&&i%9==0{k=fmt.Sprintf("root/%05d-flat",i)}
    s.uploads[uid]=&multipartUpload{bucket:"b",key:k,uploadID:uid,createdAt:time.Unix(1700000000+int64(i),1234567).UTC()}
   }
   s.mu.Unlock()
   path:=func(k,u string)string{
    q:=url.Values{"prefix":{"root/"},"delimiter":{"/"},"max-uploads":{strconv.Itoa(row.limit)},"key-marker":{k},"upload-id-marker":{u}}
    return "/b?uploads&"+q.Encode()
   }
   call:=func(p string)[]byte{
    r:=doSignedRequest(t,client,ts.URL,signer,http.MethodGet,p,nil,nil)
    defer r.Body.Close()
    out,e:=io.ReadAll(r.Body);mustOK(t,e)
    if r.StatusCode!=http.StatusOK{t.Fatal(r.StatusCode,string(out))}
    return out
   }
   base:=path(row.marker,"")
   picked:=ma2444GroupSelections.Load()
   p:=base
   var first []byte
   for page:=range 4{
    ma2444GroupMode.Store(false);w:=call(p)
    if page==0{first=w}
    ma2444GroupMode.Store(true)
    if g:=call(p);!bytes.Equal(g,w){t.Fatal("signed grouped page differs",page)}
    var r listMultipartUploadsResult
    mustOK(t,xml.Unmarshal(w,&r))
    if !r.IsTruncated{break}
    p=path(r.NextKeyMarker,r.NextUploadIdMarker)
   }
   for r:=range 3 {for k:=range 2{
    mode:=(r+k)%2==1;ma2444GroupMode.Store(mode)
    for range 3{if g:=call(base);!bytes.Equal(g,first){t.Fatal("warm page byte drift")}}
    ds:=make([]time.Duration,48)
    for j:=range ds{
     a:=time.Now();g:=call(base);ds[j]=time.Since(a)
     if !bytes.Equal(g,first){t.Fatal("timed page byte drift")}
    }
    t.Logf("MA2444 row lane=%s rep=%d bounded=%v samples=%d p50_ns=%d p95_ns=%d",row.name,r,mode,len(ds),ma2417Q(ds,50),ma2417Q(ds,95))
   }}
   picks:=ma2444GroupSelections.Load()-picked
   if (row.name=="late-small"&&picks!=0)||(row.name!="late-small"&&picks<144){t.Fatalf("dispatch did not match lane %s: %d",row.name,picks)}
  })
 }
}
