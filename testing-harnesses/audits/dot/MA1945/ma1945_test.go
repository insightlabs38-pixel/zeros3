package main

import (
 "bytes"
 "slices"
 "testing"
)

func TestMA1945PostingScratchOwnership(t *testing.T){
 const feature=uint64(0x802300002fd37c09)
 q:=&authSimilarityQuery{}
 for run:=range 8{
  e:=make([]authSimilarityEntry,0,200)
  for i:=1;i<=200;i++{
   e=append(e,authSimilarityEntry{feature,uint32(i+run*20)})
  }
  var b bytes.Buffer
  if err:=writeAuthSimilarityRun(&b,uint64(run+1),e);err!=nil{t.Fatal(err)}
  r,err:=openAuthSimilarityRun(bytes.NewReader(b.Bytes()),int64(b.Len()))
  if err!=nil{t.Fatal(err)}
  if run%2==0{r.directory=nil}
  q.runs=append(q.runs,r)
 }
 q.report.retired=[]uint32{330,337,339}
 standaloneControl:=func(t *testing.T){
  first,err:=q.runs[0].lookup(feature,4)
  if err!=nil||!slices.Equal(first,[]uint32{197,198,199,200}){t.Fatalf("unowned result %v %v",first,err)}
  second,err:=q.runs[0].lookup(feature,2)
  if err!=nil||!slices.Equal(second,[]uint32{199,200})||!slices.Equal(first,[]uint32{197,198,199,200}){t.Fatalf("standalone alias: first %v second %v error %v",first,second,err)}
 }
 standaloneControl(t)
 check:=func(t *testing.T){
  var scope authSimilarityLookupScratch
  got,err:=q.postingWindowScratch(feature,5,&scope)
  if err!=nil||!slices.Equal(got,[]uint32{334,335,336,338,340}){t.Fatalf("posting window: %v, %v",got,err)}
  miss,err:=q.postingWindowScratch(feature+1,5,&scope)
  if err!=nil||len(miss)!=0{t.Fatalf("miss: %v, %v",miss,err)}
  small,err:=q.postingWindowScratch(feature,3,&scope)
  if err!=nil||!slices.Equal(small,[]uint32{336,338,340}){t.Fatalf("small window: %v, %v",small,err)}
  if !slices.Equal(got,[]uint32{334,335,336,338,340}){t.Fatal("caller result aliased later lookup")}
  standalone,err:=q.runs[0].lookup(feature,2)
  if err!=nil||!slices.Equal(standalone,[]uint32{199,200}){t.Fatalf("standalone: %v, %v",standalone,err)}
 }
 for range 8{t.Run("parallel",func(t *testing.T){t.Parallel();for range 12{check(t)}})}
}
