//go:build linux

package main

import (
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
)

func TestMA2311VerifyBufferGrowth(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2311RoomMode.Store(0)
 gz,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 inflated,e:=gzip.NewReader(gz);mustOK(t,e)
 tar,e:=io.ReadAll(inflated);mustOK(t,e);mustOK(t,inflated.Close());mustOK(t,gz.Close())
 ops:=df83Workload(t,"json",2306)
 for _,lane:=range []string{"raw-small","preset-small","native-cold","max-raw","late-max-raw","mixed"}{
  t.Run(lane,func(t *testing.T){
   s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
   by:=make(map[[32]byte][]byte)
   var batch []compactCandidate
   add:=func(b []byte){
    d:=sha256.Sum256(b);if _,ok:=by[d];ok{return}
    by[d]=b;batch=append(batch,compactCandidate{sum:d,size:int64(len(b))})
   }
   tTier:=tierHot
   var comp *packCompressor
   if lane!="raw-small"&&lane!="max-raw"&&lane!="late-max-raw"{comp=newPackCompressor()}
   switch lane{
   case "raw-small","preset-small","mixed","late-max-raw":
    for i:=range 768{add(ops[i].body)}
   case "native-cold":
    tTier=tierCold
    for i:=range 64{p:=i*23897;add(tar[p:p+32768])}
   case "max-raw":
    for i:=range 16{p:=i*241811;add(tar[p:p+maxPackedChunkBytes])}
   }
   if lane=="late-max-raw"{add(tar[:maxPackedChunkBytes])}
   if lane=="mixed"{for i:=range 96{p:=i*23897;add(tar[p:p+65536])}}
   path,target,e:=s.stagePack(tTier,batch,func(d [32]byte)([]byte,error){return by[d],nil},func(_ compactCandidate,e error)error{return e},comp);mustOK(t,e)
   defer os.Remove(path)
   var counts [16]int
   for _,r:=range target{counts[r.codec]++}
   if lane=="preset-small"&&counts[packCodecPreset]==0||lane=="native-cold"&&counts[packCodecNative]==0||lane=="mixed"&&(counts[packCodecPreset]==0||counts[packCodecDeflate]==0){t.Fatal("missing codec precondition",counts)}
   for rep:=range 8{for arm:=range 4{
    mode:=(rep+arm)%4;ma2311RoomMode.Store(int32(mode))
    runtime.GC()
    var before,after runtime.MemStats;runtime.ReadMemStats(&before)
    start:=df72CPU()
    seen:=0
    info,rows,e:=verifyPackFileWhile(path,func(r packEntry,data,stored []byte)bool{
     if r!=target[seen]||len(stored)!=int(r.stored){t.Fatal("verification record changed",seen)}
     seen++
     if expected,ok:=by[r.sha];ok&&!bytes.Equal(data,expected){t.Fatal("logical data changed")}
     return true
    })
    cpu:=df72CPU()-start;runtime.ReadMemStats(&after);mustOK(t,e)
    if !slices.Equal(rows,target)||len(rows)!=seen{t.Fatal("verified object records changed")}
    t.Logf("MA2311 row lane=%s rep=%d mode=%d records=%d preset=%d deflate=%d native=%d alloc=%d cpu=%d id=%s",lane,rep,mode,seen,counts[packCodecPreset],counts[packCodecDeflate],counts[packCodecNative],after.TotalAlloc-before.TotalAlloc,cpu,info.id)
   }}
  })
 }
}
