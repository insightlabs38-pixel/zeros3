package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "reflect"
 "slices"
 "sync/atomic"
 "testing"
 "time"
)

var ma25bytes []byte
var ma25pos []projectionPosition
var ma25n int64
var ma25proof projectionPlan
var ma25boundary=sha256.Sum256([]byte("dot-ma25-exact-projection"))

func ma25Hints(r *rand.Rand,n,w,distinct int) []byte {
 out:=make([]byte,n*w)
 for i:=0;i<n;i++ {
  at:=i*w
  j:=r.IntN(distinct)
  h:=sha256.Sum256([]byte(fmt.Sprintf("fixed proof hint for record %d",j)))
  copy(out[at:at+w],h[:w])
 }
 return out
}
func TestMA25HintMultiplicity(t *testing.T) {
 q:=rand.New(rand.NewPCG(371,19))
 for _,w:=range []int{4,32} {
  for a:=0;a<=32;a++{
   for b:=0;b<=32;b++{
    for k:=1;k<=4;k++ {
     l,r:=ma25Hints(q,a,w,k*3),ma25Hints(q,b,w,k*3)
     if got,want:=projectionHintPositions(l,r,w,17),ma25Stock_projectionHintPositions(l,r,w,17);!reflect.DeepEqual(got,want){t.Fatal(w,a,b,k,got,want)}
    }
   }
  }
 }
}
func BenchmarkMA25Hint(b *testing.B) {
 const w=4
 for _,n:=range []int{1,2,4,8,16,128}{
  rng:=rand.New(rand.NewPCG(13,17))
  a,c:=ma25Hints(rng,n,w,n*3),ma25Hints(rng,n,w,n*3)
  b.Run(fmt.Sprint(n),func(b *testing.B){
   b.ReportAllocs()
   for b.Loop(){ma25pos=projectionHintPositions(a,c,w,0)}
  })
 }
}

func ma25Snap(n int,deep bool) snapshotDescriptorV1 {
 rows:=make([]snapshotEntryV1,n)
 for i:=range rows{
  key:=fmt.Sprintf("namespace/release-%03d/%08d:日本-&\"-\u2028",i%19,i)
  if deep {key+=fmt.Sprintf("/%x/%x",sha256.Sum256([]byte(key)),sha256.Sum256([]byte(key+"other")))}
  rows[i]=snapshotEntryV1{Key:key,ManifestUUID:"01900000-0000-7111-8000-000000001001",ManifestSHA256:fmt.Sprintf("%x",sha256.Sum256([]byte(key))),Size:int64(i*257),ETag:fmt.Sprintf("%x",i),ContentType:"application/resource"}
 }
 slices.SortFunc(rows,func(a,b snapshotEntryV1)int{if a.Key<b.Key{return -1};if a.Key>b.Key{return 1};return 0})
 return snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:"01900000-0000-7111-8000-000000001002",CreatedAt:time.Unix(1800000000,0).UTC(),SourceBucket:"example",SourcePrefix:"namespace/nonbreaking-space-é",Entries:rows}
}
func TestMA25ExactSnapshot(t *testing.T){
 for _,n:=range []int{0,1,64,1024,16384}{
  for _,deep:=range []bool{false,true}{
   original:=ma25Snap(n,deep)
   a,err:=encodeSnapshotDescriptor(original);w,e:=ma25Stock_encodeSnapshotDescriptor(original)
   if err!=nil||e!=nil||!bytes.Equal(a,w){t.Fatalf("exact frame %d %t %v %v",n,deep,err,e)}
   d,err:=decodeSnapshotDescriptor(a);if err!=nil||!reflect.DeepEqual(d,original){t.Fatalf("snapshot decode %d %t %v",n,deep,err)}
  }
 }
}
func BenchmarkMA25Snapshot(b *testing.B){
 for _,n:=range []int{64,1024,16384,65536}{
  for _,long:=range []bool{false,true}{
   fixture:=ma25Snap(n,long)
   b.Run(fmt.Sprintf("%d/%t",n,long),func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){ma25bytes,_=encodeSnapshotDescriptor(fixture)}
   })
  }
 }
}

func TestMA25AWSSizeExact(t *testing.T){
 for _,n:=range []int64{-16,-1,0,1,15,16,31,255,256,1023,4095,4096,65535,65536,1<<24,1<<32,1<<63-1}{
  if a,w:=wireAWSChunkSize(n),ma25Stock_wireAWSChunkSize(n);a!=w{t.Fatal(n,a,w)}
 }
}
func BenchmarkMA25NativeLength(b *testing.B){
 for _,n:=range []int{4,64,512}{
  x:=make([]nativeStreamRecord,n)
  for i:=range x{x[i].wire=uint32(2048+755*i%32768)}
  b.Run(fmt.Sprint(n),func(b *testing.B){b.ReportAllocs();for b.Loop(){ma25n=nativeStreamWireBytes(x)}})
 }
}

func ma25Peer(t *projectionTree,read *atomic.Int64)*projectionPeer {
 e:=&projectionCacheEntry{tree:t,bucketExists:true,mirror:true,token:[16]byte{33}}
 return &projectionPeer{boundary:t.boundary,exchange:func(op byte,token [16]byte,body []byte)([]byte,error){
  read.Add(1)
  return projectionQuery(e,op,body)
 }}
}
func ma25Project(t testing.TB,n,diff int) (*projectionTree,*projectionTree) {
 t.Helper()
 var l,r []projectionRow
 for i:=0;i<n;i++{
  k:=fmt.Sprintf("w/v-%04d/stable/path/%08d",i%77,i)
  sum:=sha256.Sum256([]byte(k))
  a:=newProjectionRow(ma25boundary,k,sum)
  a.guard=sha256.Sum256([]byte("guard/"+k))
  l=append(l,a)
  if i<diff {
   switch i%3{
    case 0:sum=sha256.Sum256([]byte("new/"+k))
    case 1:continue
    case 2:k="add/"+k
   }
  }
  r=append(r,newProjectionRow(ma25boundary,k,sum))
 }
 a,e:=newProjectionTree(ma25boundary,l)
 b,er:=newProjectionTree(ma25boundary,r)
 if e!=nil||er!=nil{t.Fatal(e,er)}
 return a,b
}
func TestMA25ExactProjectionJoin(t *testing.T){
 for _,n:=range []int{16,128,4096,24576}{
  for _,dif:=range []int{0,1,min(n,128),min(n,512)}{
   a,b:=ma25Project(t,n,dif)
   for _,mirror:=range []bool{false,true}{
    for _,strict:=range []bool{false,true}{
     var i,j atomic.Int64
     x,y:=ma25Peer(a,&i),ma25Peer(b,&i)
     u,v:=ma25Peer(a,&j),ma25Peer(b,&j)
     if e:=projectionOpenPair(x,y);e!=nil{t.Fatal(e)}
     if e:=projectionOpenPair(u,v);e!=nil{t.Fatal(e)}
     got,e:=projectionTraverse(x,y,mirror,strict)
     want,er:=ma25Stock_projectionTraverse(u,v,mirror,strict)
     if e!=nil||er!=nil||!reflect.DeepEqual(got,want)||i.Load()!=j.Load(){t.Fatalf("compare %d/%d mirror %t strict %t: %v %v",n,dif,mirror,strict,e,er)}
    }
   }
  }
 }
}
func BenchmarkMA25Projection(b *testing.B){
 for _,n:=range []int{1,8,128,1024}{
  a,c:=ma25Project(b,8192,n)
  var calls atomic.Int64
  b.Run(fmt.Sprint(n),func(b *testing.B){
   b.ReportAllocs()
   for b.Loop(){
    p,e:=projectionCompare(ma25Peer(a,&calls),ma25Peer(c,&calls),true)
    if e!=nil{b.Fatal(e)}
    ma25proof=p
   }
  })
 }
}
