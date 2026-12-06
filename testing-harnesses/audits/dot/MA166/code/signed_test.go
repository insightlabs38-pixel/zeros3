package main

import (
 "bytes"
 "errors"
 "io"
 "math"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "os"
 "slices"
 "testing"
)
func body166(n int,seed int64)[]byte{b:=make([]byte,n);_,_=rand.New(rand.NewSource(seed)).Read(b);return b}
func TestMA166SignedMixedCompletionAfterReplay(t *testing.T){
 root:=t.TempDir()
 s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 s.writeMultipartAdopt=false
 const bucket,key="complete-loose","mixed"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 body:=[][]byte{body166(int(minMultipartPartSize)+6001,16601),body166(int(minMultipartPartSize)+1963,16602),body166(443229,16603)}
 priorMin,priorSeg,priorPipe:=directPackMinBytes,smallObjectSegments,ingestAblate.noPipe
 defer func(){directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=priorMin,priorSeg,priorPipe}()
 var req []completedPartXML
 for i,b:=range body{
  directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=priorMin,priorSeg,priorPipe
  if i==1{directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=math.MaxInt64,false,true}
  tag,e:=s.UploadPart(bucket,key,id,i+1,b);if e!=nil{t.Fatal(e)}
  req=append(req,completedPartXML{PartNumber:i+1,ETag:tag})
 }
 directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=priorMin,priorSeg,priorPipe
 s.sealSegments()
 if e=s.Close();e!=nil{t.Fatal(e)}
 s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close();s.writeMultipartAdopt=false
 p,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
 packed,loose:=0,0
 for _,pt:=range p{for _,r:=range pt.chunks{d,e:=decodeHexSHA256(r.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=s.packLookup(d);ok{packed++}else{loose++}}}
 if packed==0||loose==0{t.Fatal("fixture did not restore mixed sources",packed,loose)}
 t.Logf("signed replay spans %d packed and %d loose source chunks",packed,loose)
 srv,signer:=newTestServerAndSignerFor(t,s)
 server:=httptest.NewServer(srv);defer server.Close()
 result,status,wire:=doCompleteMultipartUpload(t,server.Client(),server.URL,signer,bucket,key,id,req)
 if status!=http.StatusOK||result==nil||result.ETag!=`"`+manualMultipartETag(body)+`"`{t.Fatalf("completion response %d %s",status,wire)}
 whole:=bytes.Join(body,nil)
 resp:=doSignedRequest(t,server.Client(),server.URL,signer,http.MethodGet,"/"+bucket+"/"+key,nil,nil)
 got,e:=io.ReadAll(resp.Body);resp.Body.Close()
 if e!=nil||resp.StatusCode!=http.StatusOK||!bytes.Equal(whole,got){t.Fatal("signed GET mismatch",e)}
 if _,e=s.PutObject(bucket,"control",whole,"application/octet-stream",nil);e!=nil{t.Fatal(e)}
 _,c,e:=s.HeadObject(bucket,"control");if e!=nil{t.Fatal(e)}
 _,m,e:=s.HeadObject(bucket,key);if e!=nil{t.Fatal(e)}
 if c.ObjectSHA256!=m.ObjectSHA256||!slices.Equal(c.Chunks,m.Chunks){t.Fatal("canonical single-put differs")}
}
func TestMA166MissingLooseInputKeepsUpload(t *testing.T){
 mn,ss,np:=directPackMinBytes,smallObjectSegments,ingestAblate.noPipe
 directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=math.MaxInt64,false,true
 defer func(){directPackMinBytes,smallObjectSegments,ingestAblate.noPipe=mn,ss,np}()
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close()
 s.writeMultipartAdopt=false
 const bucket,key="failed-loose","body"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 var req []completedPart
 for i,b:=range [][]byte{body166(int(minMultipartPartSize)+2331,16651),body166(252313,16652)}{
  tag,e:=s.UploadPart(bucket,key,id,i+1,b);if e!=nil{t.Fatal(e)}
  req=append(req,completedPart{PartNumber:i+1,ETag:tag})
 }
 p,e:=s.ListParts(bucket,key,id);if e!=nil{t.Fatal(e)}
 d,e:=decodeHexSHA256(p[1].chunks[0].SHA256);if e!=nil{t.Fatal(e)}
 if _,ok:=s.packLookup(d);ok{t.Fatal("not a loose ref")}
 if e=os.Remove(s.chunkPath(d));e!=nil{t.Fatal(e)}
 if _,_,e=s.CompleteMultipartUpload(bucket,key,id,req);e==nil{t.Fatal("completion accepted unavailable source")}
 if _,e=s.lookupObject(bucket,key);!errors.Is(e,errNoSuchKey){t.Fatal("changed object visibility",e)}
 fresh,e:=s.ListParts(bucket,key,id);if e!=nil||!slices.Equal(p,fresh){t.Fatal("changed part ownership",e)}
}
