package main

import (
 "fmt"
 "testing"
)

var ma2414PartSink listPartsPage
var ma2414UploadSink listMultipartUploadsPage

func BenchmarkMA2414CleanPartPage(b *testing.B){
 for _,shape:=range []struct{name string;n,stride,marker,limit int}{
   {"dense-small",10000,1,0,32},{"dense-tail",10000,1,8800,1000},
   {"near-dense",8192,1,3155,64},{"spread",128,78,4444,16},
   {"mixed",2500,3,3200,256},{"tiny",8,393,0,1000},{"full",10000,1,0,10000},
 }{for _,modern:=range []bool{false,true}{b.Run(fmt.Sprintf("%s/%v",shape.name,modern),func(b *testing.B){
   s:=ma2410Upload(shape.n,shape.stride)
   call:=s.ma2410StockPage;if modern{call=s.ListPartsPage}
   b.ReportAllocs();b.ResetTimer()
   for i:=0;i<b.N;i++{
       p,e:=call("b","k","u",shape.marker,shape.limit)
       if e!=nil{b.Fatal(e)}
       ma2414PartSink=p
   }
 })}
 }
}

func BenchmarkMA2414CleanUploadPage(b *testing.B) {
 for _,l:=range []struct{name,prefix,delim,key,id string;limit int}{
    {"flat-first","","","","",1000},
    {"flat-late","","","account-30/00500/file","00033000",1000},
    {"prefix-late","account-15/","","account-15/00900||file","00057600",50},
    {"grouped-late","","/","account-26/","",4},
    {"zero","","/","","",0},
 }{for _,modern:=range []bool{false,true}{b.Run(fmt.Sprintf("%s/%v",l.name,modern),func(b *testing.B){
    s:=ma2411Uploads(65536)
    call:=s.ma2411StockMultipartUploads;if modern{call=s.ListMultipartUploads}
    b.ReportAllocs();b.ResetTimer()
    for i:=0;i<b.N;i++{
       p,e:=call("b",l.prefix,l.delim,l.key,l.id,l.limit)
       if e!=nil{b.Fatal(e)}
       ma2414UploadSink=p
    }
 })}
 }
}
