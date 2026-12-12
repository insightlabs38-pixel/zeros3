package main

import (
 "path/filepath"
 "slices"
 "sort"
 "testing"
)

type lr629Span struct{lo,hi int64}
type lr629Plan struct{req,bytes,wanted int64}
func lr629Cost(groups map[string][]lr629Span, window, maxGap int64) lr629Plan{
 var p lr629Plan
 for _, s:=range groups {
  s=slices.Clone(s)
  sort.Slice(s,func(a,b int)bool{return s[a].lo<s[b].lo})
  var lo,hi int64
  for _,x:=range s{
   p.wanted+=x.hi-x.lo
   for x.lo<x.hi{
    if hi>lo && x.lo>=hi && x.lo-hi<=maxGap && x.lo-lo<window {
     end:=min(x.hi,lo+window)
     p.bytes+=end-hi
     hi,x.lo=end,end
    }else{
     lo=x.lo
     hi=min(x.hi,lo+window)
     p.req++
     p.bytes+=hi-lo
     x.lo=hi
    }
   }
  }
 }
 return p
}
func TestLR629RecallBundleRanges(t *testing.T){
 r:=newDF22Remote(t)
 for _,c:=range []struct{name string; n int; bundle int64}{
  {"single",8,0},{"bundle8",8,4<<20},{"bundle32",32,4<<20},
 }{
  t.Run(c.name,func(t *testing.T){
   dir,want:=df38Setup(t,r,c.name,c.n,c.bundle)
   artifact:=filepath.Join(t.TempDir(),"backup")
   df38Backup(t,dir,artifact)
   s,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
   defer s.Close()
   rs,e:=remoteStoreFor(dir);if e!=nil{t.Fatal(e)}
   groups:=map[string][]lr629Span{}
   var packs int64
   for _,p:=range s.packSnap().packs{
    b:=remoteBodyAt(p.path)
    if b==nil{continue}
    x:=lr629Span{b.side.Offset+packHeaderSize,b.side.Offset+b.side.IndexOffset}
    if x.lo>=x.hi{continue}
    packs++
    groups[b.side.Key]=append(groups[b.side.Key],x)
   }
   if packs<2{t.Fatal("need multiple ordinary packs",packs)}
   baseline:=lr629Cost(groups,remoteScanWindow,-1)
   before:=rs.snapshot()
   rep,e:=s.remoteRecall(nil,true)
   if e!=nil{t.Fatal(e)}
   after:=rs.snapshot()
   if int64(rep.Packs)!=packs||after.GetBytes-before.GetBytes!=baseline.wanted||after.Gets-before.Gets!=baseline.req {
    t.Fatalf("model calibration failed packs %d/%d GETs %d/%d bytes %d/%d",rep.Packs,packs,after.Gets-before.Gets,baseline.req,after.GetBytes-before.GetBytes,baseline.wanted)
   }
   if e=s.Close();e!=nil{t.Fatal(e)}
   df38Read(t,dir,want)
   for _,g:=range []int64{0,4<<10,16<<10,64<<10,256<<10}{
    lane:=lr629Cost(groups,remoteScanWindow,g)
    t.Logf("LR629 row %s packs=%d remote_objects=%d actual_recall_gets=%d actual_get_bytes=%d gap=%d model_gets=%d model_bytes=%d overfetch=%d",c.name,packs,len(groups),baseline.req,baseline.wanted,g,lane.req,lane.bytes,lane.bytes-lane.wanted)
   }
  })
 }
}
