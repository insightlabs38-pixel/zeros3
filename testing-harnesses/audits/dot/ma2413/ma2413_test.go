package main

import (
 "fmt"
 "strings"
 "testing"
)

func ma2413Parts(n int) []*multipartPart{
 p:=make([]*multipartPart,n)
 for i:=range p {
    etag:=fmt.Sprintf("%016x%016x",uint64(i*4711+88),uint64(i*1619+357))
    if i&1==1{etag=strings.ToUpper(etag)}
    p[i]=&multipartPart{partNumber:i+1,etag:etag}
 }
 return p
}

func TestMA2413ExactMultipartETag(t *testing.T){
 defer func(){ma2413Mode=0}()
 for _,n:=range []int{0,1,3,4,15,16,17,511,512,10000}{
    p:=ma2413Parts(n);ma2413Mode=0
    want,e:=multipartETag(p);mustOK(t,e)
    for _,m:=range []int{1,2}{
       ma2413Mode=m
       got,e:=multipartETag(p);mustOK(t,e);if got!=want{t.Fatal("wire ETag changed",n,m)}
    }
 }
 p:=ma2413Parts(35)
 for _,bad:=range []string{"","0","0000000000000000000000000000000z","0000000000000000000000000000000000"}{
    p[18]=&multipartPart{partNumber:19,etag:bad}
    ma2413Mode=0;w,werr:=multipartETag(p)
    if werr==nil{t.Fatal("baseline did not reject malformed stored etag")}
    for _,m:=range []int{1,2}{
        ma2413Mode=m;g,e:=multipartETag(p)
        if e==nil||e.Error()!=werr.Error()||g!=w{t.Fatal("stored etag error changed",bad,m,e)}
    }
 }
}

func TestMA2413SignedMultipartETag(t *testing.T){
 defer func(){ma2413Mode=0}()
 for _,m:=range []int{1,2}{t.Run(fmt.Sprint(m),func(t *testing.T){
    ma2413Mode=m
    t.Run("complete",TestMultipart_HappyPath_TwoParts_GetHeadRangeCopy)
    t.Run("replace",TestMultipart_ReplacedPartUsesLatestUpload)
    t.Run("compare",TestMultipart_ETag_DiffersFromOrdinarySinglePutETag)
 })}
}

var ma2413Tag string
func BenchmarkMA2413MultipartETag(b *testing.B){
 for _,size:=range []int{1,16,512,10000}{for _,m:=range []int{0,1,2}{b.Run(fmt.Sprintf("%d/%d",size,m),func(b *testing.B){
   data:=ma2413Parts(size);ma2413Mode=m;defer func(){ma2413Mode=0}()
   b.ReportAllocs();b.ResetTimer()
   for i:=0;i<b.N;i++ {v,e:=multipartETag(data);if e!=nil{b.Fatal(e)};ma2413Tag=v}
 })}
 }
}
