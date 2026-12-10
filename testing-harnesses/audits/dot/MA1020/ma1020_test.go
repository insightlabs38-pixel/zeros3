package main

import (
 "bytes"
 "math/rand/v2"
 "os"
 "sort"
 "sync/atomic"
 "testing"
 "time"
)
var ma1020PackCalls,ma1020PackBytes atomic.Int64
func ma1020P95(x []int64)int64{
 sort.Slice(x,func(i,j int)bool{return x[i]<x[j]})
 return x[(len(x)*95+99)/100-1]
}
func TestMA1020NativeFrames(t *testing.T){
 g1CDCSpecific(t,"cdcref")
 ma1009Mode.Store(18)
 defer ma1009Mode.Store(0)
 for _,q:=range []struct{family,base,target string}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},
  {"curl","curl-8_10_1.tar.gz","curl-8_17_0.tar.gz"},
 }{
  t.Run(q.family,func(t *testing.T){
   p:="../../ma849/archives/"
   base,e:=os.ReadFile(p+q.base);mustOK(t,e)
   target,e:=os.ReadFile(p+q.target);mustOK(t,e)
   l:=newAuthLab(t);l.s.writeBinaryManifests=true
   l.put("base",base);l.put("target",target)
   mustOK(t,l.s.ensureFeature(agFeature))
   rec,e:=gf2PublishNative(t,l.s,l.man("base"),l.man("target"),base,target);mustOK(t,e)
   if rec==nil||rec.Root==nil{t.Fatal("no native bit patch published")}
   _,e=l.s.finishAuthorityArchive(t.Context(),0);mustOK(t,e)
   l.close()
   total,packs,_:=fb13Allocation(t,l.dir)
   if packs==0{t.Fatal("packed diagnostic has no native pack")}
   l.open()
   read:=gf2SignedReader(t,l)
   if got:=read("target",0,0);!bytes.Equal(got,target){t.Fatal("packed whole bytes differ")}
   t.Logf("MA1020 storage=%s frame=%d total=%d packs=%d id=%x",q.family,bitPatchFrameSize,total,packs,rec.Root.Rep)
   for _,cold:=range []bool{false,true}{
    for _,n:=range []int{100,4096,65536}{
     l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))
     g:=rand.New(rand.NewPCG(28,uint64(n)))
     const draws=64
     ps,bs,lat:=make([]int64,0,draws),make([]int64,0,draws),make([]int64,0,draws)
     var nRead int64
     for i:=range draws {
      off:=g.IntN(len(target)-n+1)
      if i%4==0{off=min(len(target)-n,max(0,(off/(32<<10))*(32<<10)-min(n/2,31)))}
      if cold{l.s.rep.rc.Store(newRepReadCache(repReadCacheBytes))}
      a,b:=ma1020PackCalls.Load(),ma1020PackBytes.Load()
      r:=l.s.rep.rangeReads.Load()
      begin:=time.Now()
      out:=read("target",off,n)
      lat=append(lat,time.Since(begin).Nanoseconds())
      if !bytes.Equal(out,target[off:off+n])||l.s.rep.rangeReads.Load()!=r+1{t.Fatal("exact native packed range missed")}
      v,w:=ma1020PackCalls.Load()-a,ma1020PackBytes.Load()-b
      nRead+=v
      ps,bs=append(ps,v),append(bs,w)
     }
     if nRead==0{t.Fatal("pack ReadAt path was not exercised")}
     t.Logf("MA1020 signed=%s frame=%d fresh=%v len=%d p95_pack_calls=%d p95_pack_bytes=%d p95_time=%d",q.family,bitPatchFrameSize,cold,n,ma1020P95(ps),ma1020P95(bs),ma1020P95(lat))
    }
   }
  })
 }
}
