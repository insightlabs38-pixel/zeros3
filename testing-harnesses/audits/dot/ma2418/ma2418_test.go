package main

import (
 "fmt"
 "testing"
)

func ma2418Store(n, parts int) *Store {
 s := &Store{uploads: make(map[string]*multipartUpload,n)}
 for i:=range n {
  id:=fmt.Sprintf("%08d",i)
  up:=&multipartUpload{uploadID:id,bucket:fmt.Sprintf("bucket%02d",i%8),key:fmt.Sprintf("prefix%d/key-%08d",i%19,i),parts:make(map[int]*multipartPart,parts)}
  for j:=1;j<=parts;j++ { up.parts[j]=&multipartPart{partNumber:j,size:int64(5000+i*parts+j)} }
  s.uploads[id]=up
 }
 return s
}

func ma2418StockTotals(s *Store,scope statsScope)(n,z int64){
 s.mu.Lock()
 uploads:=s.ma2418StockSnapshotLocked()
 s.mu.Unlock()
 for _,up:=range uploads {
  if !scope.matches(up.bucket,up.key) { continue }
  n++
  for _,p:=range up.parts { z+=p.size }
 }
 return
}

func TestMA2418MultipartSnapshot(t *testing.T){
 for _,shape:=range [][2]int{{0,0},{1,0},{32,3},{4,10000},{8192,0}}{
  s:=ma2418Store(shape[0],shape[1])
  for _,q:=range []statsScope{{},{bucket:"bucket01"},{bucket:"bucket01",key:"prefix1/key-00000001",prefix:"nomatch"},{bucket:"bucket01",prefix:"prefix1/"},{bucket:"absent"}} {
   cn,cz:=s.ma2418MultipartTotals(q); wn,wz:=ma2418StockTotals(s,q)
   if cn!=wn||cz!=wz { t.Fatalf("shape %v scope %+v got %d,%d want %d,%d",shape,q,cn,cz,wn,wz) }
  }
  stock:=s.ma2418StockSnapshotLocked(); trial:=s.snapshotUploads()
  m:=make(map[string]*multipartUpload,len(stock))
  for _,up:=range stock { m[up.uploadID]=up }
  if len(stock)!=len(trial) {t.Fatal("roster differs")}
  for _,up:=range trial {
   want,ok:=m[up.uploadID]
   if !ok||up==want||up==s.uploads[up.uploadID]||want.bucket!=up.bucket||want.key!=up.key||len(want.parts)!=len(up.parts){ t.Fatal("snapshot membership or identity differs",up.uploadID) }
   current:=s.uploads[up.uploadID]
   current.parts[1]=&multipartPart{partNumber:1,size:999}
   delete(s.uploads,up.uploadID)
   for j,p:=range up.parts { if want.parts[j]!=p {t.Fatal("part changed after replacement",up.uploadID,j)} }
   if (len(up.parts)>0 && up.parts[1]==current.parts[1]) || (len(up.parts)==0 && up.parts[1]!=nil) {t.Fatal("published snapshot is aliased")}
   delete(m,up.uploadID)
  }
  if len(m)!=0 { t.Fatal("lost session",len(m)) }
 }
}

var ma2418Sink []*multipartUpload
var ma2418TotalsSink int64

func BenchmarkMA2418(b *testing.B){
 for _,row:=range []struct{ name string; n,p int }{{"tiny",8,2},{"empty",65536,0},{"sparse",16384,2},{"heavy",128,1024}}{
  s:=ma2418Store(row.n,row.p)
  for _,candidate:=range []bool{false,true}{
   name:="stock"; if candidate {name="candidate"}
   b.Run(row.name+"/snapshot/"+name,func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){
     s.mu.Lock()
     if candidate { ma2418Sink=s.snapshotUploadsLocked() } else { ma2418Sink=s.ma2418StockSnapshotLocked() }
     s.mu.Unlock()
    }
    ma2418Sink=nil
   })
   for _,lane:=range []struct{name string; scope statsScope}{{"all",statsScope{}},{"one",statsScope{bucket:"bucket01",key:"prefix1/key-00000001"}}}{
    b.Run(row.name+"/totals_"+lane.name+"/"+name,func(b *testing.B){
     b.ReportAllocs()
     for b.Loop(){
      if candidate { n,z:=s.ma2418MultipartTotals(lane.scope); ma2418TotalsSink=n+z } else { n,z:=ma2418StockTotals(s,lane.scope); ma2418TotalsSink=n+z }
     }
    })
   }
  }
 }
}
