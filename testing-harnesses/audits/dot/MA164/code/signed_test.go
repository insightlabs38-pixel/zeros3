package main

import (
 "fmt"
 "math/rand"
 "net/http"
 "net/http/httptest"
 "slices"
 "testing"
)
func TestMA164SignedPartsAfterReplay(t *testing.T){
 root:=t.TempDir()
 s,e:=OpenStore(root);if e!=nil{t.Fatal(e)}
 const bucket,key="signed-parts","archive/item"
 if e=s.CreateBucket(bucket);e!=nil{t.Fatal(e)}
 id,e:=s.CreateMultipartUpload(bucket,key,"application/octet-stream",nil);if e!=nil{t.Fatal(e)}
 var nums []int
 for _,j:=range rand.New(rand.NewSource(16437)).Perm(1600){
  n:=8000+j
  if _,e=s.UploadPart(bucket,key,id,n,[]byte(fmt.Sprintf("part-%d",n)));e!=nil{t.Fatal(e)}
  nums=append(nums,n)
 }
 for _,n:=range []int{1,6,32,64,129,2000,10000}{
  if _,e=s.UploadPart(bucket,key,id,n,[]byte(fmt.Sprintf("part-%d",n)));e!=nil{t.Fatal(e)}
  nums=append(nums,n)
 }
 if _,e=s.UploadPart(bucket,key,id,9000,[]byte("replacement-body"));e!=nil{t.Fatal(e)}
 if e=s.Close();e!=nil{t.Fatal(e)}
 s,e=OpenStore(root);if e!=nil{t.Fatal(e)};defer s.Close()
 slices.Sort(nums)
 srv,signer:=newTestServerAndSignerFor(t,s)
 ts:=httptest.NewServer(srv);defer ts.Close()
 for _,q:=range [][2]int{{0,16},{31,48},{7980,16},{8999,16},{9999,1},{10000,16},{0,1000},{9400,0}}{
  marker,k:=q[0],q[1]
  result,status:=doListPartsQuery(t,ts.Client(),ts.URL,signer,bucket,key,id,fmt.Sprintf("part-number-marker=%d&max-parts=%d",marker,k))
  if status!=http.StatusOK{t.Fatalf("%d %+v",status,q)}
  lower,_:=slices.BinarySearch(nums,marker+1)
  want:=nums[lower:min(lower+k,len(nums))]
  more:=k>0&&lower+k<len(nums)
  if len(result.Part)!=len(want)||result.IsTruncated!=more {t.Fatalf("case %+v has wrong page",q)}
  if more&&result.NextPartNumberMarker!=want[len(want)-1] {t.Fatal("wrong cursor")}
  for i,v:=range result.Part {if v.PartNumber!=want[i]{t.Fatal("wrong part")}}
 }
}
func TestMA164CompatibilitySelection(t *testing.T){
 // A fixture supplied to the selector from a historical/internal state needs
 // the original general ordering path rather than bounded bitmap indexing.
 parts:=make(map[int]*multipartPart)
 for n:=1;n<=180;n++{parts[n]=&multipartPart{partNumber:n}}
 parts[10001]=&multipartPart{partNumber:10001}
 for _,start:=range []int{0,64,9999,10000,10001}{
  for _,k:=range []int{1,16,180,1000}{
   a,b:=orderedPartPage164(parts,start,k),bitmapPartPage101(parts,start,k)
   if a.truncated!=b.truncated||a.nextPartNumberMarker!=b.nextPartNumberMarker||!slices.Equal(a.parts,b.parts){t.Fatal("changed loaded-state ordering")}
  }
 }
}
