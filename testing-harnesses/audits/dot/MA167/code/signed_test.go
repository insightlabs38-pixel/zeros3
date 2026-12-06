package main

import (
 "bytes"
 "io"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "testing"
)
func TestMA167SignedPagedReplay(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 root:=t.TempDir();s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 if e=s.enableMultipartPages();e!=nil{t.Fatal(e)}
 srv,signer:=newTestServerAndSignerFor(t,s)
 first:=httptest.NewServer(srv);defer first.Close()
 const bucket,key="paged-signed","body"
 if e=doCreateBucket(t,first.Client(),first.URL,signer,bucket);e!=nil{t.Fatal(e)}
 id:=doCreateMultipartUpload(t,first.Client(),first.URL,signer,bucket,key)
 bodies:=[][]byte{make([]byte,11<<20),make([]byte,11<<20),make([]byte,11<<20)}
 for i,b:=range bodies{_,_=rand.New(rand.NewSource(int64(11266+i))).Read(b)}
 var parts []completedPartXML
 for iteration,i:=range []int{0,1,2,0,2,1,0}{
  tag,status,msg:=doUploadPart(t,first.Client(),first.URL,signer,bucket,key,id,i+1,bodies[i])
  if status!=http.StatusOK{t.Fatalf("part %d: %d %s",iteration,status,msg)}
  if iteration<3 {parts=append(parts,completedPartXML{PartNumber:i+1,ETag:tag})} else {parts[i].ETag=tag}
 }
 first.Close()
 if e=s.Close();e!=nil{t.Fatal(e)}
 s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
 p,e:=s.ListParts(bucket,key,id);if e!=nil||len(p)!=3{t.Fatal(e)}
 for _,part:=range p{if part.pages==""{t.Fatal("expected a true native paged part")}}
 srv,signer=newTestServerAndSignerFor(t,s)
 second:=httptest.NewServer(srv);defer second.Close()
 lp,status:=doListPartsQuery(t,second.Client(),second.URL,signer,bucket,key,id,"max-parts=2")
 if status!=http.StatusOK||len(lp.Part)!=2||!lp.IsTruncated||lp.NextPartNumberMarker!=2{t.Fatal("replay cursor")}
 result,status,msg:=doCompleteMultipartUpload(t,second.Client(),second.URL,signer,bucket,key,id,parts)
 if status!=http.StatusOK||result==nil||result.ETag!=`"`+manualMultipartETag(bodies)+`"`{t.Fatalf("complete %d %s",status,msg)}
 resp:=doSignedRequest(t,second.Client(),second.URL,signer,http.MethodGet,"/"+bucket+"/"+key,nil,nil)
 got,e:=io.ReadAll(resp.Body);resp.Body.Close()
 if e!=nil||resp.StatusCode!=http.StatusOK||!bytes.Equal(got,bytes.Join(bodies,nil)){t.Fatal("read back mismatch",e)}
}
