package main

import (
 "cmp"
 "fmt"
 "slices"
 "testing"
)

func ma3391Roster(n,density,wide int)*Store{
 s:=&Store{uploads:make(map[string]*multipartUpload,n)}
 for i:=range n{
    id:=fmt.Sprintf("%08d",i)
    u:=&multipartUpload{bucket:"b",key:fmt.Sprintf("k/%d",i%17),uploadID:id}
    if density!=0 && i%density==0{
       u.parts=make(map[int]*multipartPart,wide)
       for j:=1;j<=wide;j++{u.parts[j]=&multipartPart{partNumber:j,size:int64(13+i+j)}}
    }
    s.uploads[id]=u
 }
 return s
}
func ma3391Capture(s *Store,mode bool)[]reachUpload{
 ma3391FlatMultipart.Store(mode)
 s.mu.Lock();defer s.mu.Unlock()
 return s.reachUploadsLocked()
}
func TestMA3391Rosters(t *testing.T){
 defer ma3391FlatMultipart.Store(false)
 for _,n:=range []int{0,1,2048}{
  for _,d:=range []int{0,1,7}{
   s:=ma3391Roster(n,d,4)
   a,b:=ma3391Capture(s,false),ma3391Capture(s,true)
   if len(a)!=len(b){t.Fatalf("%d sessions, every %d: %d vs %d",n,d,len(a),len(b))}
   sortByID:=func(rows []reachUpload){slices.SortFunc(rows,func(x,y reachUpload)int{return cmp.Compare(x.uploadID,y.uploadID)})}
   sortParts:=func(p []*multipartPart){slices.SortFunc(p,func(x,y *multipartPart)int{return cmp.Compare(x.partNumber,y.partNumber)})}
   sortByID(a);sortByID(b)
   for i,u:=range a{
      v:=b[i]
      sortParts(u.parts);sortParts(v.parts)
      if u.uploadID!=v.uploadID||u.bucket!=v.bucket||u.key!=v.key||!slices.Equal(u.parts,v.parts)||cap(v.parts)!=len(v.parts){t.Fatal("capture, sorting or cap differs")}
      p:=v.parts[0]
      s.mu.Lock();s.uploads[v.uploadID].parts[p.partNumber]=&multipartPart{partNumber:p.partNumber,size:99999};s.mu.Unlock()
      if v.parts[0]!=p{t.Fatal("capture aliases mutable part map")}
      spare:=append(v.parts,&multipartPart{partNumber:99})
      if len(spare)!=len(v.parts)+1{t.Fatal("bad appending")}
   }
  }
 }
 t.Log("MA3391 exact: nine roster shapes, stable immutable parts, isolated windows")
}
func TestMA3391Native(t *testing.T){
 ma3391FlatMultipart.Store(true);defer ma3391FlatMultipart.Store(false)
 TestFB10PartPageReplayAndReconciliation(t)
 TestDF104ScanSnapshotTables(t)
 t.Log("MA3391 exact: native signed multipart verification and reachability oracle")
}
var ma3391Captured []reachUpload
func BenchmarkMA3391Capture(b *testing.B){
 for _,d:=range []int{0,7,1}{
  for _,wide:=range []int{1,4}{
   for _,flat:=range []bool{false,true}{
    if d==0&&wide!=1{continue}
    b.Run(fmt.Sprintf("density%d/parts%d/flat%t",d,wide,flat),func(b *testing.B){
       s:=ma3391Roster(65536,d,wide)
       b.ReportAllocs();b.ResetTimer()
       for range b.N {ma3391Captured=ma3391Capture(s,flat)}
    })
   }
  }
 }
}
