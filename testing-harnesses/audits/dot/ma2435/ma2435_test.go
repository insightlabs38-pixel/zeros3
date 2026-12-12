package main

import (
 "bytes"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
)

func TestMA2435SignedMultipartWireBytes(t *testing.T){
 srv,signer:=newTestServerAndSigner(t)
 ts:=httptest.NewServer(srv);defer ts.Close()
 client:=ts.Client()
 mustOK(t,doCreateBucket(t,client,ts.URL,signer,"b"))
 id:=doCreateMultipartUpload(t,client,ts.URL,signer,"b","test-parts")
 s:=srv.store
 s.mu.Lock()
 for i:=1;i<=1010;i++{
  ts:=time.Unix(int64(1700000000+i),123456789).UTC()
  s.uploads[id].parts[i]=&multipartPart{partNumber:i,size:1024+int64(i),etag:fmt.Sprintf("%032x",i),uploadedAt:ts}
  k:=fmt.Sprintf("fixture-%05d",i)
  s.uploads[k]=&multipartUpload{uploadID:k,bucket:"b",key:fmt.Sprintf("grp/%04d-猫&/leaf",i/2),createdAt:ts}
 }
 s.mu.Unlock()
 compare:=func(path string,want []byte){
  r:=doSignedRequest(t,client,ts.URL,signer,http.MethodGet,path,nil,nil)
  defer r.Body.Close()
  body,e:=io.ReadAll(r.Body);mustOK(t,e)
  if r.StatusCode!=http.StatusOK||r.Header.Get("Content-Type")!="application/xml"||!bytes.Equal(body,want){
   t.Fatalf("response mismatch %s code %d bytes %d/%d",path,r.StatusCode,len(body),len(want))
  }
 }
 for _,marker:=range []int{0,333,999,1010}{
  for _,limit:=range []int{16,1000}{
   page,e:=s.ListPartsPage("b","test-parts",id,marker,limit);mustOK(t,e)
   out:=listPartsResult{Bucket:"b",Key:"test-parts",UploadId:id,PartNumberMarker:marker,NextPartNumberMarker:page.nextPartNumberMarker,MaxParts:limit,IsTruncated:page.truncated}
   for _,p:=range page.parts{
    out.Part=append(out.Part,partXML{PartNumber:p.partNumber,LastModified:iso8601(p.uploadedAt),ETag:`"`+p.etag+`"`,Size:p.size})
   }
   compare(fmt.Sprintf("/b/test-parts?uploadId=%s&max-parts=%d&part-number-marker=%d",id,limit,marker),out.appendXML(nil))
  }
 }
 for _,o:=range []struct{p,d,query string}{{"grp/","","prefix=grp%2F"},{"grp/","/","prefix=grp%2F&delimiter=%2F"},{"not-found","","prefix=not-found"},{"","",""}}{
  for _,limit:=range []int{16,1000}{
   page,e:=s.ListMultipartUploads("b",o.p,o.d,"","",limit);mustOK(t,e)
   out:=listMultipartUploadsResult{Bucket:"b",Prefix:o.p,Delimiter:o.d,NextKeyMarker:page.nextKeyMarker,NextUploadIdMarker:page.nextUploadIDMarker,MaxUploads:limit,IsTruncated:page.truncated}
   for _,u:=range page.uploads{out.Upload=append(out.Upload,uploadXML{Key:u.key,UploadId:u.uploadID,Initiated:iso8601(u.createdAt)})}
   for _,k:=range page.commonPrefixes{out.CommonPrefixes=append(out.CommonPrefixes,xmlCommonPrefix{Prefix:k})}
   path:=fmt.Sprintf("/b?uploads&max-uploads=%d",limit)
   if o.query!=""{path+="&"+o.query}
   compare(path,out.appendXML(nil))
  }
 }
}
