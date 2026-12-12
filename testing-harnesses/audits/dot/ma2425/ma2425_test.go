package main

import (
 "fmt"
 "reflect"
 "testing"
)

func ma2425PartStore(n int, clustered bool)*Store{
 u:=&multipartUpload{bucket:"b",key:"k",uploadID:"u",parts:make(map[int]*multipartPart,n)}
 for i:=range n {
  number:=1+i*9999/max(n-1,1)
  if clustered{number=10000-n+1+i}
  u.parts[number]=&multipartPart{partNumber:number,size:int64(i)}
 }
 return &Store{uploads:map[string]*multipartUpload{"u":u}}
}

func TestMA2425MultipartBitmapTail(t *testing.T){
 ma2417Modern.Store(false)
 for _,n:=range []int{1,127,129,257,1024,10000} {
  for _,clustered:=range []bool{false,true}{
   s:=ma2425PartStore(n,clustered);parts:=s.uploads["u"].parts
   for _,marker:=range []int{-1,0,1,63,64,65,4444,9199,9200,9983,9984,9999,10000,10001}{
    for _,limit:=range []int{1,16,32,1000} {
     want,err:=s.ListPartsPage("b","k","u",marker,limit);mustOK(t,err)
     old,ready:=boundedMultipartPartPage(parts,marker,limit)
     got,ok:=ma2425TailMultipartPartPage(parts,marker,limit)
     // Stock can emit nil rather than an empty capacity-only slice.
     if !ready||!ok||!reflect.DeepEqual(got,old)||len(want.parts)!=len(got.parts)||want.truncated!=got.truncated||want.nextPartNumberMarker!=got.nextPartNumberMarker{
      t.Fatal("paging drift",n,clustered,marker,limit,ready,ok)
     }
     for i,p:=range want.parts{if p!=got.parts[i]{t.Fatal("part order drift",i)}}
    }
   }
  }
 }
}

var ma2425Page listPartsPage

func BenchmarkMA2425(b *testing.B){
 for _,row:=range []struct{name string;n,mark,cap int;cluster bool}{{"small-first",127,0,16,false},{"threshold-mid",129,4444,16,false},{"threshold-late",129,9200,16,false},{"sparse-mid",257,4444,16,false},{"sparse-late",1024,9200,16,false},{"dense-short",10000,4444,32,false},{"dense-full",10000,0,1000,false},{"clustered-late",129,9200,16,true}} {
  s:=ma2425PartStore(row.n,row.cluster);ps:=s.uploads["u"].parts
  for _,name:=range []string{"sort","bitmap","tail"} {
   b.Run(row.name+"/"+name,func(b *testing.B){
    b.ReportAllocs()
    for b.Loop() {
     switch name{
     case "sort":ma2425Page,_=s.ListPartsPage("b","k","u",row.mark,row.cap)
     case "bitmap":s.mu.Lock();ma2425Page,_=boundedMultipartPartPage(ps,row.mark,row.cap);s.mu.Unlock()
     case "tail":s.mu.Lock();ma2425Page,_=ma2425TailMultipartPartPage(ps,row.mark,row.cap);s.mu.Unlock()
     default: b.Fatal(fmt.Sprint(name))
     }
    }
   })
  }
 }
}
