package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "io"
 "maps"
 "slices"
 "testing"
 "time"
)

type ma1993Range struct {off int64; size int}
func TestMA1993RemoteFirstTouchReadPolicy(t *testing.T){
 r:=newDF22Remote(t)
 dir,_:=df38Setup(t,r,"first-touch",8,0)
 rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
 objs,e:=imageRemoteInventory(dir);if e!=nil{t.Fatal(e)}
 keys:=slices.Sorted(maps.Keys(objs))
 var key string;var size int64
 for _,k:=range keys{if s:=objs[k].entry.Size;s>size{key,size=k,s}}
 if size<56*remotePageBytes{t.Fatal("not enough valid remote pages",size)}
 var whole bytes.Buffer
 if e=rs.stream(context.Background(),key,size,func()io.Writer{whole.Reset();return &whole});e!=nil{t.Fatal(e)}
 ref:=whole.Bytes()
 if sha256.Sum256(ref)!=objs[key].entry.SHA256||remoteCacheBytes<=0{t.Fatal("need verified ordinary source and enabled page cache")}
 for _,lane:=range []string{"one-off","subpage-sequential","recurring","mixed"}{
  var reqs []ma1993Range
  switch lane{
  case "one-off":
   for i:=int64(0);i<48;i++{reqs=append(reqs,ma1993Range{(i*13%53)*remotePageBytes+2048,4096})}
  case "subpage-sequential":
   for i:=int64(0);i<24;i++{for j:=int64(0);j<4;j++{reqs=append(reqs,ma1993Range{i*remotePageBytes+j*4096,4096})}}
  case "recurring":
   for i:=int64(0);i<48;i++{reqs=append(reqs,ma1993Range{i%6*remotePageBytes+i%4*4096,4096})}
  case "mixed":
   for i:=int64(0);i<40;i++{
    reqs=append(reqs,ma1993Range{(i+7)*remotePageBytes+2048,4096},ma1993Range{i%6*remotePageBytes+i%4*4096,4096})
   }
  }
  for rep:=range 6{for k:=range 3{
   mode:=(rep+k)%3
   rs.invalidate(key,0,size)
   var tags [256]int64
   for i:=range tags{tags[i]=-1}
   before:=rs.snapshot()
   var b [4096]byte
   start:=time.Now()
   for _,q:=range reqs{
    m:=q.off/remotePageBytes
    slot:=int((uint64(m)*0x9e3779b97f4a7c15)>>56)
    cached:=mode==0||(mode==2&&tags[slot]==m)
    // Once a page has been seen, an overlapping request can use the stock
    // page/cache path. This table is an exact per-object probe, not a new
    // shared admission policy.
    tags[slot]=m
    if e=rs.readAt(key,size,b[:q.size],q.off,cached);e!=nil{t.Fatal(e)}
    if !bytes.Equal(b[:q.size],ref[q.off:q.off+int64(q.size)]){t.Fatal("exact source extent mismatch")}
   }
   ns:=time.Since(start).Nanoseconds()
   z:=rs.snapshot()
   t.Logf("MA1993 row %s pair=%d mode=%d requests=%d gets=%d wire=%d pagehits=%d wall_ns=%d",lane,rep,mode,len(reqs),z.Gets-before.Gets,z.GetBytes-before.GetBytes,z.PageHits-before.PageHits,ns)
  }}
 }
}
