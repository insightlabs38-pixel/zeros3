package main

import (
 "fmt"
 "net/http/httptest"
 "net/url"
 "testing"
)
func TestMA162SignedWidePagination(t *testing.T) {
 srv,signer:=newTestServerAndSigner(t)
 s:=srv.store
 const bucket="signed-list"
 if e:=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 expected:=map[string]string{}
 for i:=0;i<73;i++{
  key:=fmt.Sprintf("test/r-%03d",i)
  obj,e:=s.PutObject(bucket,key,[]byte(key),"text/plain",nil)
  if e!=nil{t.Fatal(e)}
  orig,e:=s.readVerifiedManifest(obj.manifestUUID,obj.manifestSHA256)
  if e!=nil{t.Fatal(e)}
  expected[key]=iso8601(orig.CreatedAt)
 }
 s.sealSegments()
 ts:=httptest.NewServer(srv);defer ts.Close()
 query:="prefix=test%2F&max-keys=31"
 cursor:=""
 idx:=0
 for range 3 {
  full:=query
  if cursor!=""{full+="&continuation-token="+url.QueryEscape(cursor)}
  got:=doListObjectsV2(t,ts.Client(),ts.URL,signer,bucket,full)
  if got.KeyCount!=min(31,73-idx) || len(got.Contents)!=got.KeyCount {t.Fatalf("key count %d at %d",got.KeyCount,idx)}
  for _,o:=range got.Contents {
   key:=fmt.Sprintf("test/r-%03d",idx);idx++
   if o.Key!=key||o.LastModified!=expected[o.Key] {t.Fatalf("unexpected entry %+v at %d",o,idx)}
  }
  if got.IsTruncated!=(idx<73){t.Fatal("incorrect truncation")}
  cursor=got.NextContinuationToken
 }
 if idx!=73||cursor!=""{t.Fatal("incorrect final page")}
}
