package main

import (
 "fmt"
 "math/rand"
 "net/http/httptest"
 "net/url"
 "testing"
)

func TestMA163SignedGroupedPagination(t *testing.T){
 srv,signer:=newTestServerAndSigner(t)
 s:=srv.store
 const bucket="groups-signed"
 if e:=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 times:=map[string]string{}
 for i,j:=range rand.New(rand.NewSource(26544)).Perm(410) {
  key:=fmt.Sprintf("objects/p-%05d",j)
  obj,e:=s.PutObject(bucket,key,[]byte(key),"text/plain",nil);if e!=nil{t.Fatal(e)}
  m,e:=s.readVerifiedManifest(obj.manifestUUID,obj.manifestSHA256);if e!=nil{t.Fatal(e)}
  times[key]=iso8601(m.CreatedAt)
  if (i+1)%24==0{s.sealSegments()}
 }
 s.sealSegments()
 pg,e:=s.ListObjectsV2(bucket,"objects/","","",173);if e!=nil||len(pg.contents)!=173||!listMetadataGroup163(s,pg.contents){t.Fatalf("grouped lane not selected: %v",e)}
 remote:=httptest.NewServer(srv);defer remote.Close()
 query:="prefix=objects%2F&max-keys=173"
 cursor:=""
 idx:=0
 for range 3 {
  full:=query
  if cursor!=""{full+="&continuation-token="+url.QueryEscape(cursor)}
  r:=doListObjectsV2(t,remote.Client(),remote.URL,signer,bucket,full)
  if r.KeyCount!=min(173,410-idx)||len(r.Contents)!=r.KeyCount{t.Fatal("part counts")}
  for _,obj:=range r.Contents {
   key:=fmt.Sprintf("objects/p-%05d",idx);idx++
   if obj.Key!=key||obj.LastModified!=times[key]{t.Fatalf("changed key or time at %d",idx)}
  }
  cursor=r.NextContinuationToken
  if r.IsTruncated!=(idx<410){t.Fatal("cursor state")}
 }
 if idx!=410||cursor!=""{t.Fatal("final cursor")}
}
