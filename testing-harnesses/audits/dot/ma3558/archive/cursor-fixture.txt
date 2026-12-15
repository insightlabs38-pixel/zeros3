package main

import (
 "fmt"
 "reflect"
 "testing"
)

func ma2408Uploads(n int)*Store{
 s:=&Store{uploads:make(map[string]*multipartUpload,n),buckets:map[string]*bucketEntry{"b":{}}}
 for i:=range n{
    id:=fmt.Sprintf("%08d",i)
    bank:=i%32
    ordinal:=i/64
    key:=fmt.Sprintf("account-%02d/%05d/file",bank,ordinal)
    if bank%5==0 {key=fmt.Sprintf("account-%02d/%05d||file",bank,ordinal)}
    bucket:="b";if i%17==0{bucket="other"}
    s.uploads[id]=&multipartUpload{uploadID:id,bucket:bucket,key:key}
 }
 return s
}

func TestMA2408UploadListExact(t *testing.T){
 defer func(){ma2408Mode=0}()
 s:=ma2408Uploads(8192)
 for _,prefix:=range []string{"","account-","account-01/","account-10/00000"}{
 for _,delim:=range []string{"","/","||"}{
 for _,after:=range []string{"","account-00/","account-01/00021/file","account-01/00050","account-10/00100||file","z"}{
 for _,id:=range []string{"","00002000","99999999"}{
 for _,limit:=range []int{0,1,2,19,1000}{
   ma2408Mode=0
   expected,e:=s.ListMultipartUploads("b",prefix,delim,after,id,limit);mustOK(t,e)
   for m:=1;m<=2;m++{
     ma2408Mode=m
     got,e:=s.ListMultipartUploads("b",prefix,delim,after,id,limit);mustOK(t,e)
     if !reflect.DeepEqual(expected,got){t.Fatalf("page differs prefix=%q delim=%q key=%q id=%q limit=%d mode=%d",prefix,delim,after,id,limit,m)}
   }
 }
 }
 }
 }
 }
 for m:=0;m<=2;m++{
    ma2408Mode=m
    if _,e:=s.ListMultipartUploads("does-not-exist","","","","",0);e!=errNoSuchBucket{t.Fatal("lost bucket check",m,e)}
 }
}

func TestMA2408SignedUploadList(t *testing.T) {
 defer func(){ma2408Mode=0}()
 for _,m:=range []int{1,2}{t.Run(fmt.Sprint(m),func(t *testing.T){
    ma2408Mode=m
    t.Run("matrix",TestListMultipartUploads_Pagination_Matrix)
    t.Run("same-key",TestListMultipartUploads_Pagination_SameKeyMultipleUploadIDs_PageSplit)
    t.Run("common-prefix",TestListMultipartUploads_Pagination_CommonPrefixBoundary)
    t.Run("multichar",TestListMultipartUploads_Delimiter_MultiCharacter)
    t.Run("restart",TestListMultipartUploads_Pagination_RestartStableOrdering)
 })}
}

var ma2408UploadPageSink listMultipartUploadsPage
func BenchmarkMA2408UploadList(b *testing.B){
 for _,l:=range []struct{name,prefix,delim,key,id string;limit int}{
    {"flat-first","","","","",1000},
    {"flat-late","","","account-30/00500/file","00033000",1000},
    {"prefix-late","account-15/","","account-15/00900||file","00057600",50},
    {"grouped-late","","/","account-26/","",4},
    {"zero","","/","","",0},
 }{for _,m:=range []int{0,1,2}{b.Run(fmt.Sprintf("%s/%d",l.name,m),func(b *testing.B){
    ma2408Mode=m;defer func(){ma2408Mode=0}()
    s:=ma2408Uploads(65536)
    b.ReportAllocs();b.ResetTimer()
    for i:=0;i<b.N;i++{
       p,e:=s.ListMultipartUploads("b",l.prefix,l.delim,l.key,l.id,l.limit)
       if e!=nil{b.Fatal(e)}
       ma2408UploadPageSink=p
    }
 })}
 }
}
