package main

import (
 "bytes"
 "crypto/sha256"
 "sync/atomic"
 "testing"
)

func TestMA1748ChunkCacheFitBoundary(t *testing.T) {
 c:=newChunkCache(1<<20)
 limit:=int64(1<<20)/chunkCacheShards-chunkCacheEntryOverhead
 var none *chunkCache
 if none.canFit(1) || newChunkCache(0).canFit(1) || c.canFit(0) || c.canFit(limit+1) || !c.canFit(limit) {
  t.Fatal("fit disagrees with immutable shard cap")
 }
 p:=bytes.Repeat([]byte{3},int(limit+1))
 h:=sha256.Sum256(p)
 for range 3 { c.offer(&h,p,c.epoch.Load()) }
 if c.stats().Entries!=0 {t.Fatal("oversize entry was stored")}
 p=p[:limit]
 h=sha256.Sum256(p)
 c.offer(&h,p,c.epoch.Load());c.offer(&h,p,c.epoch.Load())
 if b,ok:=c.get(&h);!ok||!bytes.Equal(b,p) {t.Fatal("exact-fit admission did not preserve the payload")}
 if c.stats().Bytes!=int64(1<<20)/chunkCacheShards {t.Fatal("entry charge differs from fit check")}
}

func TestMA1748SmallCacheBlockedRangeStaysPartial(t *testing.T) {
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","1")
 dir,data:=b5Blocked(t)
 s,err:=OpenStore(dir);mustOK(t,err);defer s.Close()
 _,m,err:=s.HeadObject("b","a");mustOK(t,err)
 st:=s.packSnap()
 var offset int64
 var found bool
 for _,ref:=range m.Chunks {
  h,e:=decodeHexSHA256(ref.SHA256);mustOK(t,e)
  loc,ok:=st.lookup(h)
  if ok && isBlockedCodec(loc.codec) && ref.Length > (1<<20)/chunkCacheShards-chunkCacheEntryOverhead {
   offset+=8192;found=true;break
  }
  offset+=ref.Length
 }
 if !found{t.Fatal("fixture did not contain a blocked record above the shard cap")}
 var partial atomic.Int64
 s.packTrace=&packTrace{OnRecord:func(_ *[32]byte,_ int32,_ int64,_ uint32,logical uint32,codec byte,_,_ int64){
  if isBlockedCodec(codec)&&logical<=1<<15{partial.Add(1)}
 }}
 for range 3 {
  partial.Store(0)
  _,_,got,e:=s.GetObjectRange("b","a",byteRange{offset,offset+4095});mustOK(t,e)
  if !bytes.Equal(got,data[offset:offset+4096])||partial.Load()==0{t.Fatal("repeated range did not remain on the existing partial path")}
 }
}
