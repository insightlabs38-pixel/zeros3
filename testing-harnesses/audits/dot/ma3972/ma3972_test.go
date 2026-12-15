package main

import (
 "fmt"
 "runtime"
 "sync/atomic"
 "testing"
 "time"
)

var ma3960Mode atomic.Int32

func TestMA3972SignedProjectionScopes(t *testing.T){
 defer ma3960Mode.Store(0)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 src,dst:=newAuthLab(t),newAuthLab(t)
 mustOK(t,src.s.ensureFeature(journalBinFeature));src.s.writeBinaryJournal=true
 put:=func(l *authLab,key string,body []byte){
  _,e:=l.s.PutObject("b",key,body,"text/plain",nil);mustOK(t,e)
 }
 prefixes:=[]string{"alpha","bravo","charlie"}
 for _,prefix:=range prefixes{
   for i:=range 96{
    key:=fmt.Sprintf("%s/%05d",prefix,i)
    value:=fmt.Appendf(nil,"fixed payload %05d",i)
    put(src,key,value);put(dst,key,value)
   }
 }
 put(src,"alpha/00031",[]byte("updated value"))
 ss,sc:=fb16TestServer(t,src,"source",true,false)
 ds,dc:=fb16TestServer(t,dst,"destination",true,true)
 cfg:=namespaceReplicateConfig{Source:sc,Dest:dc,SourcePrefix:"alpha",DestPrefix:"alpha",Incremental:true,Workers:2}
 reset:=func(){
  for _,p:=range []*projectionCache{ss.projections,ds.projections}{
   p.mu.Lock();p.entries=nil;p.mu.Unlock()
  }
 }
 run:=func(cfg namespaceReplicateConfig,want int){
  objects,d,e:=namespaceReplicationObjects(cfg);mustOK(t,e)
  if !d.active||len(d.plan.edits)!=want||len(objects)!=want{t.Fatalf("unexpected signed edit plan: %+v",d.plan)}
 }
 for round:=0;round<9;round++{
  if testRace&&round>0{break}
  for _,mode:=range []int32{int32(round%2),1-int32(round%2)}{
   ma3960Mode.Store(mode);reset()
   for pass:=range 2{
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    started:=time.Now();run(cfg,1);ns:=time.Since(started).Nanoseconds()
    runtime.ReadMemStats(&after)
    t.Logf("MA3972 price round=%d arm=%d warm=%d ns=%d bytes=%d calls=%d",round,mode,pass,ns,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
   }
  }
 }
 ma3960Mode.Store(1);reset();run(cfg,1)
 a,_:=projectionReplicationScopes(cfg)
 readEntry:=func(scope projectionScope)*projectionCacheEntry{
   ss.projections.mu.Lock();defer ss.projections.mu.Unlock()
   return ss.projections.entries[scope]
 }
 entry:=readEntry(a)
 if entry==nil||!entry.tree.ma3960Sparse{t.Fatal("small signed source scope did not use sparse tree")}
 for i:=96;i<160;i++{put(src,fmt.Sprintf("alpha/%05d",i),fmt.Appendf(nil,"add %d",i))}
 run(cfg,65)
 if readEntry(a)!=entry||entry.tree.ma3960Sparse{t.Fatal("same signed cache entry did not promote the growing scope")}
 for _,p:=range prefixes[1:]{
    other:=cfg;other.SourcePrefix,other.DestPrefix=p,p
    run(other,0)
 }
 if readEntry(a)!=nil{t.Fatal("oldest signed scope survived 2-entry cache")}
 run(cfg,65)
 if next:=readEntry(a);next==nil||next==entry||next.tree.ma3960Sparse{t.Fatal("evicted grown scope did not rebuild densely")}
 t.Log("MA3972 exact: cold/warm signed plans, warm sparse growth, fixed-cache eviction")
}
