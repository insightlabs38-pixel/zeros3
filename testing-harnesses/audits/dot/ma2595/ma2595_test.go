package main
import (
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "runtime"
 "slices"
 "testing"
 "time"
)
func stockMA2595(src []syncChunkDescriptor) []syncChunkDescriptor{
 c:=make([]syncLocalChunk,len(src))
 for i,d:=range src{c[i]=syncLocalChunk{SHA256:d.SHA256,Length:d.Length}}
 return buildSyncPlan(c,0).unique
}
func TestMA2595ReplicaDescriptorReuse(t *testing.T){
 for _,tc:=range [][2]int{{0,1},{1,1},{8192,8192},{8192,40},{8192,1},{8192,4000}}{
  n,uniq:=tc[0],tc[1]
  in:=make([]syncChunkDescriptor,n); var x [8]byte
  for i:=range in{
   binary.LittleEndian.PutUint64(x[:],uint64(i%uniq))
   h:=sha256.Sum256(x[:])
   // Deliberately vary length of repeated descriptors. Deduplication
   // must preserve the first declared length and leave validation to
   // the same server-side checks it always used.
   in[i]=syncChunkDescriptor{SHA256:hex.EncodeToString(h[:]),Length:int64(4096+i)}
  }
  saved:=slices.Clone(in)
  want:=stockMA2595(in)
  for rep:=range 5{for k:=range 3{
   arm:=(rep+k)%3
   fn:=stockMA2595;if arm==2{fn=uniqueReplicaChunks}
   var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
   got:=fn(in); dur:=time.Since(start);runtime.ReadMemStats(&b)
   if !slices.Equal(in,saved)||!slices.Equal(got,want){t.Fatal("input or first occurrence changed",tc,arm)}
   if arm==2&&n>0&&n==uniq&&&got[0]!=&in[0]{t.Fatal("distinct plan duplicated input")}
   t.Logf("MA2595 n=%d unique=%d rep=%d arm=%d alloc=%d elapsed_ns=%d",n,len(got),rep,arm,b.TotalAlloc-a.TotalAlloc,dur.Nanoseconds())
  }}
 }
}
