package main
import(
 "fmt"
 "reflect"
 "testing"
)
func TestMA1708ConservativeHistoryThreshold(t *testing.T){
 df56Writer(t,true)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 for _,b:=range []string{"a","b"}{mustOK(t,s.CreateBucket(b))}
 for i:=range 640{
  b:="a"
  if i>=300{b="b"}
  key:=fmt.Sprintf("retained-%05d",i)
  for v:=range 2{
   _,e=s.PutObject(b,key,[]byte(fmt.Sprintf("native history %d version %d",i,v)),"application/octet-stream",nil);mustOK(t,e)
  }
 }
 mustOK(t,s.nsConsolidate(true))
 prefix:=make([]reachStep,1,1024)
 prefix[0]=reachStep{bucket:"b",key:"unchanged prefix"}
 d,e:=s.appendHistoryReachSteps(prefix);mustOK(t,e)
 if len(d)!=641||cap(d)!=641||&d[0]==&prefix[0]{t.Fatal("large block path not exercised",len(d),cap(d))}
 zero:=0
 prune,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"a",KeepLast:&zero});mustOK(t,e)
 mustOK(t,s.ApplyHistoryPrune(&prune))
 if s.ns.hist==nil||s.ns.hist.dir.Rows<640{t.Fatal("expected unmerged historical overlay")}
 old,e:=s.snapshotHistory();mustOK(t,e)
 if len(old)!=340{t.Fatal("unexpected retained overlay",len(old))}
 d,e=s.appendHistoryReachSteps(prefix);mustOK(t,e)
 if len(d)!=341||&d[0]!=&prefix[0]{t.Fatal("pruned overlay should select sparse path",len(d),cap(d))}
 for i,o:=range old {
  x:=o.entry
  want:=reachStep{kind:stepManifest,scope:scopeHistory,bucket:o.bucket,key:o.key,key2:x.versionID,uuid:x.manifestUUID,sha:x.manifestSHA256}
  if !reflect.DeepEqual(want,d[i+1]){t.Fatal("overlay proof changed",i)}
 }
}
