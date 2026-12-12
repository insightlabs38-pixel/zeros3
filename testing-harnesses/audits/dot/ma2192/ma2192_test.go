package main

import (
 "bytes"
 "slices"
 "testing"
 "unsafe"
)

func TestMA2192RemoteIndexActualCacheBudget(t *testing.T) {
 c:=&remoteReadIndexes
 defer ma2186Mode.Store(0)
 defer ma2192Charge.Store(false)
 old:=remoteReadIndexCacheBytes
 defer func(){remoteReadIndexCacheBytes=old}()
 clearCache:=func(){c.Lock();c.m,c.order,c.used=map[remoteReadIndexKey]*remoteReadIndex{},nil,0;c.Unlock()}
 defer clearCache()
 r:=newDF22Remote(t)
 dir,bodies:=df22Store(t,20,1_400_000)
 s:=df23Offload(t,dir,r,"")
 defer s.Close()
 df23Ranges(t,s,bodies,2,4096)
 type entry struct {
  path string
  body *remoteBody
  wire int64
  count int64
  first remoteReadEntry
 }
 var all []entry
 for _,p:=range s.packSnap().packs {
   b:=remoteBodyAt(p.path)
   if b==nil||b.side.ReadIndexBytes==0 {continue}
   ix:=b.readIndex(p.path)
   if ix==nil||len(ix.entries)==0 {continue}
   all=append(all,entry{p.path,b,b.side.ReadIndexBytes,int64(len(ix.entries)),ix.entries[0]})
 }
 if len(all)<2 {t.Fatal("actual native indexed packs",len(all))}
 slices.SortFunc(all,func(a,b entry)int{if a.wire<b.wire{return -1};if a.wire>b.wire{return 1};return 0})
 chosen:=all[:2]
 var serialized,entryCount int64
 for _,x:=range chosen {serialized+=x.wire;entryCount+=x.count}
 budget:=serialized+8*entryCount
 if len(all)<3 {t.Log("two independent indexed native packs")}
 for _,charge:=range []bool{false,true} {
  for _,mode:=range []int32{0,1}{
   clearCache()
   remoteReadIndexCacheBytes=budget
   ma2186Mode.Store(mode)
   ma2192Charge.Store(charge)
   ma2192Parsed.Store(0)
   for j:=range 20 {
     x:=chosen[j%len(chosen)]
     ix:=x.body.readIndex(x.path)
     if ix==nil{t.Fatal("native verified read index")}
     e,ok:=ix.find(x.first.off)
     if !ok||e.kind!=x.first.kind||!bytes.Equal(e.data,x.first.data){t.Fatal("same exact native entry",charge,mode)}
   }
   c.Lock()
   var actual int64
   for key,ix:=range c.m {
      for _,x:=range chosen {if key.path==x.path {actual+=x.wire}}
      actual+=int64(cap(ix.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))+int64(cap(ix.starts))*4+int64(cap(ix.search))*8
   }
   kept,reported:=len(c.order),c.used
   c.Unlock()
   if charge&&actual!=reported {t.Fatal("whole retained array bytes",actual,reported)}
   t.Logf("MA2192 row mode=%d charged=%t n=%d wire=%d budget=%d kept=%d reported=%d backing=%d parses=%d",mode,charge,len(chosen),serialized,budget,kept,reported,actual,ma2192Parsed.Load())
  }
 }
}
