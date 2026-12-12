package main

import (
 "fmt"
 "math"
 "reflect"
 "testing"
)

func ma2407Upload(count,stride int)*Store{
 u:=&multipartUpload{uploadID:"u",bucket:"b",key:"k",parts:make(map[int]*multipartPart,count)}
 for i:=0;i<count;i++{
    n:=1+i*stride
    if n>maxPartNumber{panic("bad fixture bounds")}
    u.parts[n]=&multipartPart{partNumber:n,size:int64(i+1),etag:"original"}
 }
 return &Store{uploads:map[string]*multipartUpload{"u":u}}
}

func TestMA2407PartPageExact(t *testing.T){
 defer func(){ma2407Mode=0}()
 for _,shape:=range [][2]int{{0,1},{8,393},{128,78},{4999,2},{10000,1}}{
  s:=ma2407Upload(shape[0],shape[1])
  for _,marker:=range []int{math.MinInt,-1,0,1,63,64,65,777,6453,9983,9999,10000,math.MaxInt}{
   for _,limit:=range []int{-1,0,1,31,32,999,1000,10000,math.MaxInt}{
    ma2407Mode=0
    want,e:=s.ListPartsPage("b","k","u",marker,limit);mustOK(t,e)
    for mode:=1;mode<=2;mode++{
      ma2407Mode=mode
      got,e:=s.ListPartsPage("b","k","u",marker,limit);mustOK(t,e)
      if !reflect.DeepEqual(want,got){t.Fatalf("page differs: fixture=%v marker=%d limit=%d mode=%d",shape,marker,limit,mode)}
    }
   }
  }
  if shape[0]>0 {
     replacement:=&multipartPart{partNumber:1,size:889,etag:"replacement"}
     s.uploads["u"].parts[1]=replacement
     for mode:=0;mode<=2;mode++{ma2407Mode=mode;p,e:=s.ListPartsPage("b","k","u",0,1);mustOK(t,e);if len(p.parts)!=1||p.parts[0]!=replacement{t.Fatal("part replacement hidden",mode)}}
  }
 }
}

func TestMA2407SignedPartPage(t *testing.T){
 defer func(){ma2407Mode=0}()
 for _,mode:=range []int{1,2}{t.Run(fmt.Sprint(mode),func(t *testing.T){
    ma2407Mode=mode
    t.Run("cursor",TestListParts_Pagination)
    t.Run("invalid",TestListParts_Pagination_InvalidQueryValues)
    t.Run("replace",TestListParts_Pagination_OverwrittenPartNoDuplicate)
    t.Run("reopen",TestListParts_Pagination_RestartThenPaginate)
 })}
}

var ma2407PageSink listPartsPage
func BenchmarkMA2407PartPage(b *testing.B){
 for _,l:=range []struct{name string;count,stride,marker,limit int}{
   {"dense-small",10000,1,0,32},{"dense-tail",10000,1,8800,1000},
   {"spread",128,78,4444,16},{"mixed",2500,3,3200,256},
   {"tiny",8,393,0,1000},{"full",10000,1,0,10000},
 }{for _,mode:=range []int{0,1,2}{b.Run(fmt.Sprintf("%s/%d",l.name,mode),func(b *testing.B){
    ma2407Mode=mode;defer func(){ma2407Mode=0}()
    s:=ma2407Upload(l.count,l.stride)
    b.ReportAllocs();b.ResetTimer()
    for i:=0;i<b.N;i++{p,e:=s.ListPartsPage("b","k","u",l.marker,l.limit);if e!=nil{b.Fatal(e)};ma2407PageSink=p}
 })}
 }
}
