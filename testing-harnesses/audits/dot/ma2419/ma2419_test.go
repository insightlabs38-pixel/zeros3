package main

import (
 "cmp"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "hash"
 "maps"
 "slices"
 "testing"
)

type ma2419View struct{ bucket,key,id string; lo,hi int }
type ma2419Row struct{ number int; part *multipartPart }
type ma2419Roster struct{ views []ma2419View; rows []ma2419Row }

func ma2419Capture(s *Store) ma2419Roster {
 s.mu.Lock()
 defer s.mu.Unlock()
 out:=ma2419Roster{views:make([]ma2419View,0,len(s.uploads))}
 for _,u:=range s.uploads {
  lo:=len(out.rows)
  for n,p:=range u.parts {out.rows=append(out.rows,ma2419Row{n,p})}
  out.views=append(out.views,ma2419View{u.bucket,u.key,u.uploadID,lo,len(out.rows)})
 }
 return out
}

func ma2419Less(a,b ma2419Row)int{return cmp.Compare(a.number,b.number)}

func ma2419Visit(out ma2419Roster, f func(v ma2419View,n int,p *multipartPart)){
 var sorted []ma2419Row
 for _,u:=range out.views {
  span:=out.rows[u.lo:u.hi]
  if len(span)>1 {
   sorted=append(sorted[:0],span...)
   slices.SortFunc(sorted,ma2419Less)
   span=sorted
  }
  for _,r:=range span {f(u,r.number,r.part)}
 }
}

func ma2419OldVisit(out []*multipartUpload,f func(v ma2419View,n int,p *multipartPart)){
 for _,u:=range out {
  v:=ma2419View{bucket:u.bucket,key:u.key,id:u.uploadID}
  for _,n:=range slices.Sorted(maps.Keys(u.parts)){f(v,n,u.parts[n])}
 }
}

func ma2419Store(n,parts,stride int)*Store{
 s:=&Store{uploads:make(map[string]*multipartUpload,n)}
 for i:=range n {
  id:=fmt.Sprintf("upload-%08d",i)
  u:=&multipartUpload{bucket:fmt.Sprintf("b-%d",i%13),key:fmt.Sprintf("k-%08d",i/3),uploadID:id,parts:make(map[int]*multipartPart,parts)}
  for j:=1;j<=parts;j++ {
   num:=1+(j-1)*stride
   if num>10000{panic("fixture outside part limit")}
   u.parts[num]=&multipartPart{partNumber:num,size:int64(8192+j%199),etag:fmt.Sprintf("%032x",i*97+j)}
  }
  s.uploads[id]=u
 }
 return s
}

func ma2419WriteRow(h hash.Hash, n int, p *multipartPart){
 var b [16]byte
 binary.LittleEndian.PutUint64(b[:],uint64(n))
 binary.LittleEndian.PutUint64(b[8:],uint64(p.size))
 h.Write(b[:]);h.Write([]byte(p.etag))
}

func TestMA2419CompactMultipartRootView(t *testing.T) {
 for _,shape:=range [][3]int{{0,0,1},{100,0,1},{4096,2,4981},{4,10000,1},{48,128,77}} {
  s:=ma2419Store(shape[0],shape[1],shape[2])
  stock:=s.snapshotUploads()
  compact:=ma2419Capture(s)
  if len(stock)!=len(compact.views)||len(compact.rows)!=shape[0]*shape[1]{t.Fatal("view cardinality drift")}
  compare:=func(){
   got,want:=map[ma2419View]hash.Hash{},map[ma2419View]hash.Hash{}
   visit:=func(m map[ma2419View]hash.Hash)func(ma2419View,int,*multipartPart) {
    return func(v ma2419View,n int,p *multipartPart) {
     v.lo,v.hi=0,0
     if h:=m[v];h!=nil {ma2419WriteRow(h,n,p)} else {h=sha256.New();m[v]=h;ma2419WriteRow(h,n,p)}
    }
   }
   for _,u:=range compact.views {if s:=got[ma2419View{bucket:u.bucket,key:u.key,id:u.id}];s!=nil{t.Fatal("duplicate upload")};got[ma2419View{bucket:u.bucket,key:u.key,id:u.id}]=sha256.New()}
   for _,u:=range stock {want[ma2419View{bucket:u.bucket,key:u.key,id:u.uploadID}]=sha256.New()}
   ma2419Visit(compact,visit(got));ma2419OldVisit(stock,visit(want))
   if len(got)!=len(want){t.Fatal("lost upload")}
   for v,w:=range want {if g:=got[v];g==nil||!slices.Equal(g.Sum(nil),w.Sum(nil)){t.Fatal("ordered part roots differ",v)}}
  }
  compare()
  for id,u:=range s.uploads {u.parts[1]=&multipartPart{size:1,partNumber:1,etag:"replaced"};delete(s.uploads,id)}
  compare()
 }
}

var ma2419Old []*multipartUpload
var ma2419New ma2419Roster
var ma2419Sum int64

func BenchmarkMA2419(b *testing.B){
 for _,row:=range []struct{name string; n,p,stride int}{{"tiny",8,2,19},{"empty",65536,0,1},{"narrow",16384,2,4291},{"wide",128,1024,1},{"sparse",128,128,77}}{
  s:=ma2419Store(row.n,row.p,row.stride)
  for _,visit:=range []bool{false,true}{
   lane:="capture";if visit {lane="visit"}
   for _,compact:=range []bool{false,true}{
    mode:="stock";if compact {mode="compact"}
    b.Run(row.name+"/"+lane+"/"+mode,func(b *testing.B){
     b.ReportAllocs()
     add:=func(_ ma2419View,n int,p *multipartPart){ma2419Sum+=p.size+int64(n)}
     for b.Loop(){
      if compact {ma2419New=ma2419Capture(s);if visit {ma2419Visit(ma2419New,add)}} else {
       ma2419Old=s.snapshotUploads();if visit {ma2419OldVisit(ma2419Old,add)}
      }
     }
     ma2419Old=nil;ma2419New=ma2419Roster{}
    })
   }
  }
 }
}
