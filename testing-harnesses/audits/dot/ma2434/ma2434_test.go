package main

import (
 "bytes"
 "io"
 "net/http"
 "net/http/httptest"
 "net/url"
 "testing"
)

func TestMA2434SignedMultipartRosterLifecycle(t *testing.T){
 ma2417Modern.Store(true)
 defer ma2417Modern.Store(false)
 defer ma2434Enabled.Store(false)
 dir:=t.TempDir()
 s,e:=OpenStore(dir);mustOK(t,e)
 s.ma2434Roster=ma2429New(s)
 srv,signer:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(srv)
 for _,bucket:=range []string{"b","other"}{mustOK(t,doCreateBucket(t,ts.Client(),ts.URL,signer,bucket))}
 exact:=func(path string)[]byte{
  var prior []byte
  for i:=0;i<3;i++{
   ma2434Enabled.Store(i!=0)
   r:=doSignedRequest(t,ts.Client(),ts.URL,signer,http.MethodGet,path,nil,nil)
   got,err:=io.ReadAll(r.Body);mustOK(t,err);mustOK(t,r.Body.Close())
   if r.StatusCode!=http.StatusOK{t.Fatal("unexpected signed list status",path,r.StatusCode,string(got))}
   if i==0{prior=got}else if !bytes.Equal(prior,got){t.Fatal("cache returned different signed bytes",path,string(got),string(prior))}
  }
  return prior
 }
 flat:="/b?uploads&max-uploads=1000"
 same1:=doCreateMultipartUpload(t,ts.Client(),ts.URL,signer,"b","same")
 same2:=doCreateMultipartUpload(t,ts.Client(),ts.URL,signer,"b","same")
 stay:=doCreateMultipartUpload(t,ts.Client(),ts.URL,signer,"b","under/stay")
 if got:=exact(flat);!bytes.Contains(got,[]byte(same1))||!bytes.Contains(got,[]byte(same2)){t.Fatal("missing same-key upload")}
 exact("/b?uploads&key-marker=same&upload-id-marker="+url.QueryEscape(same1)+"&max-uploads=1")
 exact("/b?uploads&prefix=under%2F&delimiter=%2F&max-uploads=1")
 s.mu.Lock();r0:=s.ma2434Roster.generations["b"];s.mu.Unlock()
 _=doCreateMultipartUpload(t,ts.Client(),ts.URL,signer,"other","unrelated")
 etag,code,_:=doUploadPart(t,ts.Client(),ts.URL,signer,"b","same",same2,1,[]byte("new part"))
 if code!=http.StatusOK{t.Fatal(code)}
 etag,code,_=doUploadPart(t,ts.Client(),ts.URL,signer,"b","same",same2,1,[]byte("replacement"))
 if code!=http.StatusOK{t.Fatal(code)}
 s.mu.Lock()
 after:=s.ma2434Roster.generations["b"];alive:=s.ma2434Roster.saved!=nil
 s.mu.Unlock()
 if after!=r0||!alive{t.Fatal("unrelated write changed selected roster or removed its cache")}
 old:=exact(flat)
 r:=doSignedRequest(t,ts.Client(),ts.URL,signer,http.MethodDelete,"/b/same?uploadId="+url.QueryEscape(same1),nil,nil)
 mustOK(t,r.Body.Close());if r.StatusCode!=http.StatusNoContent{t.Fatal(r.StatusCode)}
 removed:=exact(flat)
 if bytes.Equal(old,removed)||bytes.Contains(removed,[]byte(same1)){t.Fatal("abort did not leave membership")}
 _,status,raw:=doCompleteMultipartUpload(t,ts.Client(),ts.URL,signer,"b","same",same2,[]completedPartXML{{PartNumber:1,ETag:etag}})
 if status!=http.StatusOK{t.Fatal("unexpected completion",status,string(raw))}
 done:=exact(flat)
 if bytes.Contains(done,[]byte(same2))||!bytes.Contains(done,[]byte(stay)){t.Fatal("completion left stale roster")}
 ts.Close();mustOK(t,s.Close())
 s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 s.ma2434Roster=ma2429New(s)
 srv,signer=newTestServerAndSignerFor(t,s)
 ts=httptest.NewServer(srv);defer ts.Close()
 got:=exact(flat)
 if !bytes.Equal(got,done){t.Fatal("reopen changed persisted upload membership")}
}
