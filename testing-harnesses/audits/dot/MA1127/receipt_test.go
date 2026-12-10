package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "testing"
)

type ma1127Control struct{ key,uuid string; source []byte }
func ma1127PublishRoots(t *testing.T,s *Store,count,fragments int) []ma1127Control{
 t.Helper()
 out:=make([]ma1127Control,0,count)
 for i:=0;i<count;i++{
  const chunk=4096
  data:=make([]byte,fragments*chunk)
  for at:=0;at<len(data);at+=32{
   var seed [16]byte
   binary.LittleEndian.PutUint64(seed[:8],uint64(i))
   binary.LittleEndian.PutUint64(seed[8:],uint64(at))
   z:=sha256.Sum256(seed[:]);copy(data[at:],z[:])
  }
  key:=fmt.Sprintf("fragmented-%03d.bin",i)
  if _,e:=s.PutObject("b",key,data,"x",nil);e!=nil{t.Fatal(e)}
  e,man:=repManifestOf(t,s,"b",key)
  sha:=sha256.Sum256(data)
  if man.ObjectSHA256!=fmt.Sprintf("%x",sha){t.Fatal("ordinary manifest proof differs")}
  d:=&repDesc{Size:int64(len(data))}
  for j:=0;j<len(data);j+=chunk{
   q,e:=s.casWrite(data[j:j+chunk]);mustOK(t,e)
   d.Refs=append(d.Refs,repChunkRef{SHA:q,Len:chunk})
  }
  o:=&repObject{Kind:repKindConcat,Size:int64(len(data)),Members:[]repMember{{Role:repStored,SHA:sha,Size:int64(len(data))}}}
  raw,err:=o.marshal();mustOK(t,err)
  id,err:=s.casWrite(raw);mustOK(t,err)
  r:=&repRoot{ManifestUUID:e.manifestUUID,ObjSHA:sha,ObjSize:int64(len(data)),Rep:id,Descs:map[[32]byte]*repDesc{sha:d}}
  mustOK(t,s.publishRepRoot(r))
  out=append(out,ma1127Control{key,e.manifestUUID,data})
 }
 return out
}
func TestMA1127CompetingRootsCalibration(t *testing.T){
 useLooseLayout(t,"calibrate the explicit manifest-backed representation path")
 l:=newAuthLab(t)
 l.s.setRepMode(repModePrefer)
 defer l.close()
 a:=ma1127PublishRoots(t,l.s,16,128)
 read:=gf2SignedReader(t,l)
 cache:=l.s.repCache()
 cache.mu.Lock();prior:=cache.max;cache.max=4<<20;cache.mu.Unlock()
 defer func(){cache.purge();cache.mu.Lock();cache.max=prior;cache.mu.Unlock()}()
 before:=l.s.rep.fallbacks.Load()
 for _,num:=range []int{0,4,8,12,16}{
  cache.purge()
  for pass:=0;pass<2;pass++{
   for i,c:=range a[:num]{
    at:=i*3181+153+pass*11741
    b:=read(c.key,at,4096)
    if !bytes.Equal(b,c.source[at:at+4096]){t.Fatal("root route signed source bytes differ",c.key)}
   }
  }
  cache.mu.Lock()
  roots:=len(cache.roots);var charged int64
  for _,c:=range a[:num]{
   e,ok:=cache.roots[c.uuid]
   if ok{charged+=e.cost}
  }
  total:=cache.cost
  cache.mu.Unlock()
  if roots!=num||total>4<<20||(num>0&&charged==0){t.Fatal("did not observe real competition",num,roots,charged,total)}
  t.Logf("signed=%d real_roots=%d root_charge=%d total=%d",2*num,roots,charged,total)
 }
 if l.s.rep.fallbacks.Load()!=before{t.Fatal("competing requests fell back")}
}
