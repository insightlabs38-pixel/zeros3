package main

import(
 "bytes"
 "encoding/json"
 "fmt"
 "reflect"
 "runtime"
 "strings"
 "testing"
 "time"
)

func TestMA2657SignedAliasPlanningApprovesRosterOnce(t *testing.T){
 old:=ma2657UseApproved
 defer func(){ma2657UseApproved=old}()
 const n=160
 p:=newDF86ReplPeers(t,n)
 seed:=bytes.Repeat(genRandomBytes(260000,1<<20),65)
 _,e:=p.src.store.PutObject("source","seed",seed,"application/octet-stream",nil);mustOK(t,e)
 objects:=make([]xmlContent,0,n)
 for i:=range n{
  k:=fmt.Sprintf("objects/%03d",i)
  _,_,e=p.src.store.CopyObject(CopyObjectRequest{SrcBucket:"source",SrcKey:"seed",DstBucket:"source",DstKey:k});mustOK(t,e)
  objects=append(objects,xmlContent{Key:k,Size:int64(len(seed))})
 }
 si,e:=discoverZeroS3Sync(p.cfg.Source);mustOK(t,e)
 di,e:=discoverZeroS3Sync(p.cfg.Dest);mustOK(t,e)
 ma2657UseApproved=false
 expected:=&nativeReplWindow{objects:objects}
 mustOK(t,planNativeReplWindow(p.cfg,si,di,expected))
 if len(expected.commits)!=n||len(expected.failures)!=0{t.Fatalf("unexpected baseline: %d %d",len(expected.commits),len(expected.failures))}
 for rep:=range 5{for j:=range 3{
  arm:=(rep+j)%3
  ma2657UseApproved=arm==2
  w:=&nativeReplWindow{objects:objects}
  var a,z runtime.MemStats
  runtime.ReadMemStats(&a);start:=time.Now()
  e:=planNativeReplWindow(p.cfg,si,di,w)
  ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
  mustOK(t,e)
  if !reflect.DeepEqual(w,expected){t.Fatal("planned data diverged")}
  t.Logf("MA2657 rep=%d arm=%d prepared=%d chunks=%d ns=%d alloc=%d",rep,arm,len(w.commits),len(w.commits[0].Chunks),ns,z.TotalAlloc-a.TotalAlloc)
 }}
 if p.count("destination "+nativeBatchCommit)!=0{t.Fatal("planning benchmark dispatched commit")}
}

func TestMA2657BadRosterOrPerKeySizeStillRefused(t *testing.T){
 refs:=[][]syncChunkDescriptor{{{SHA256:strings.Repeat("a",64),Length:3}},{{SHA256:"invalid",Length:3}}}
 good:=nativeApproveSourceRosters(refs)
 req:=nativeBatchObject{Bucket:"b",Key:"k",WantRoster:true}
 for _,c:=range []struct{ref int;size int64;ok bool}{{1,3,true},{1,4,false},{2,3,false},{3,3,false}}{
  d:=syncObjectDescriptor{Protocol:zeros3SyncProtocolVersion,CDC:zeros3SyncCDCFormat,Hash:zeros3SyncHashAlgorithm,Bucket:"b",Key:"k",Size:c.size,NativeRoster:c.ref}
  raw,e:=json.Marshal(d);mustOK(t,e)
  got,e:=nativeObjectDescriptionUsingApproved(nativeBatchItem{Status:200,Body:raw},req,refs,good)
  if (e==nil)!=c.ok||c.ok&&len(got.Chunks)!=1{t.Fatalf("invalid roster or logical length accepted: %+v %v",c,e)}
 }
}
