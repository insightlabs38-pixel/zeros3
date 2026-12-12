//go:build linux

package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func ma2369Clear() {
 c:=&remoteReadIndexes;c.Lock();defer c.Unlock()
 clear(c.m);c.order=nil;c.used=0
}
func TestMA2369DictionarySidecarAdmission(t *testing.T) {
 g1CDCSpecific(t,"layout")
 const hot,walk=192,768
 oldSeg,oldCap:=smallObjectSegments,remoteReadIndexCacheBytes
 smallObjectSegments=false
 defer func(){smallObjectSegments=oldSeg;remoteReadIndexCacheBytes=oldCap;ma2369Clear()}()
 back:=newDF22Remote(t)
 dir:=df23Native(t,map[string][]byte{"a":b5Text(2369,4<<20),"b":b5Text(2370,4<<20)})
 s:=df23Offload(t,dir,back,"");defer s.Close()
 var body *remoteBody
 var stub string
 var offset uint64
 var sum [32]byte
 for _,p:=range s.packSnap().packs{
  b:=remoteBodyAt(p.path)
  if b==nil||b.side.ReadIndexBytes==0{continue}
  idx:=b.readIndex(p.path)
  if idx==nil{continue}
  for _,entry:=range idx.entries{
   if entry.kind==remoteReadRecord{
    body,stub,offset,sum=b,p.path,entry.off,sha256.Sum256(entry.data)
    break
   }
  }
  if body!=nil{break}
 }
 if body==nil{t.Fatal("no actual verified LZRC dictionary entry")}
 charge:=body.readIndex(stub).bytes
 paths:=make([]string,hot+walk)
 alias:=t.TempDir()
 for i:=range paths{paths[i]=filepath.Join(alias,fmt.Sprintf("seed-%04d",i));mustOK(t,os.Link(stub,paths[i]))}
 remoteReadIndexCacheBytes=charge*384
 for _,scenario:=range []string{"return-to-spans","convert-recent-whole-to-spans","all-fit"}{
  t.Run(scenario,func(t *testing.T){
   for _,admit:=range []bool{true,false}{
    ma2369Clear()
    if scenario=="all-fit"{remoteReadIndexCacheBytes=charge*int64(len(paths))}else{remoteReadIndexCacheBytes=charge*384}
    get:=func(i int,include bool){
     x:=body.ma2369ReadIndex(paths[i],include)
     if x==nil{t.Fatal("verified identity failed")}
     e,ok:=x.find(offset)
     if !ok||e.kind!=remoteReadRecord||sha256.Sum256(e.data)!=sum{t.Fatal("returned dictionary bytes differ")}
    }
    for i:=range hot{get(i,true)}
    start:=ma2369ParseCalls.Load()
    for i:=hot;i<len(paths);i++{get(i,admit)}
    mid:=ma2369ParseCalls.Load()
    switch scenario{
    case "convert-recent-whole-to-spans":
     for i:=len(paths)-1;i>=len(paths)-hot;i--{get(i,true)}
    default:
     for i:=range hot{get(i,true)}
    }
    after:=ma2369ParseCalls.Load()
    c:=&remoteReadIndexes;c.Lock();slots,used:=len(c.m),c.used;c.Unlock()
    n:=after-mid
    want:=uint64(0)
    if scenario=="return-to-spans"&&admit||scenario=="convert-recent-whole-to-spans"&&!admit{want=hot}
    if mid-start!=walk || n!=want || used>remoteReadIndexCacheBytes{t.Fatal("unexpected parse or cache budget outcome",mid-start,n,want,used)}
    t.Logf("MA2369 trace scenario=%s admit=%t hot=%d whole=%d charge=%d budget=%d verify_parses=%d return_parses=%d slots=%d charged=%d",scenario,admit,hot,walk,charge,remoteReadIndexCacheBytes,mid-start,n,slots,used)
   }
  })
 }
}
