package main

import(
 "fmt"
 "maps"
 "reflect"
 "testing"
)
func TestMA1701HistoryBlocksKeepOrderedExactTail(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 prefix:=[]reachStep{{kind:stepManifest,scope:scopeCurrent,bucket:"b",key:"prefix"}}
 empty,e:=s.appendHistoryReachSteps(prefix);mustOK(t,e)
 if len(empty)!=1||&empty[0]!=&prefix[0]{t.Fatal("empty history changed prefix allocation")}
 for i:=range 275{
  for v:=range 4{
   _,e=s.PutObject("b",fmt.Sprintf("key-%06d",i),[]byte(fmt.Sprintf("valid history %d revision %d",i,v)),"application/octet-stream",nil);mustOK(t,e)
  }
 }
 mustOK(t,s.nsConsolidate(true))
 for v:=range 5{
  _,e=s.PutObject("b","key-000000",[]byte(fmt.Sprintf("overlay history %d",v)),"application/octet-stream",nil);mustOK(t,e)
 }
 s.sealSegments()
 old,e:=s.snapshotHistory();mustOK(t,e)
 if len(old)!=830{t.Fatal("missing native history",len(old))}
 steps,e:=s.appendHistoryReachSteps(prefix);mustOK(t,e)
 if len(steps)!=len(old)+1||cap(steps)!=len(steps)||!reflect.DeepEqual(prefix[0],steps[0]){t.Fatal("flattened history capacity/prefix mismatch")}
 for i,old:=range old{
  e:=old.entry
  want:=reachStep{kind:stepManifest,scope:scopeHistory,bucket:old.bucket,key:old.key,key2:e.versionID,uuid:e.manifestUUID,sha:e.manifestSHA256}
  if !reflect.DeepEqual(steps[i+1],want){t.Fatal("historical root order or identity changed",i)}
 }
 a,e:=s.computeReachabilityObserved(false,func(_ rootScope,_,_ string,_ []chunkRef){});mustOK(t,e)
 b,e:=s.computeReachability(false);mustOK(t,e)
 if !a.OK() || !b.OK() || !maps.Equal(a.ManifestSHA,b.ManifestSHA)||!maps.Equal(a.ChunkLength,b.ChunkLength){
  t.Fatal("legacy observed proof differs from blocked unobserved proof")
 }
}
