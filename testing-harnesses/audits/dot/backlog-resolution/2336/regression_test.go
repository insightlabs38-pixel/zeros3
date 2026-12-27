package main
import("bytes";"crypto/sha256";"fmt";"os";"path/filepath";"runtime";"slices";"testing";"time")
func TestBacklogNativeVerifiedCompaction2336(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("source"))
 for _,rows:=range []int{512,2048}{
  stage:=t.TempDir();var descs []authSimilarityStageRun;var actualRows int;var sourceBytes int64
  for g:=0;g<8;g++{
   var entries []authSimilarityEntry
   for k:=0;k<rows/8;k++{
    id:=g*(rows/8)+k+1
    start:=id*97313%(len(raw)-(32<<10));p:=append(bytes.Clone(raw[start:start+(32<<10)]),[]byte(fmt.Sprintf("actual source %d",id))...)
    key:=fmt.Sprintf("source-%d-%d",rows,id);_,e=s.PutObject("source",key,p,"application/octet-stream",nil);must(e)
    _,read,e:=s.GetObject("source",key);must(e);if !bytes.Equal(p,read){t.Fatal("actual source read")}
    f,e:=authSketchAt(bytes.NewReader(read),int64(len(read)),16);must(e);slices.Sort(f);f=slices.Compact(f)
    for _,v:=range f{entries=append(entries,authSimilarityEntry{feature:v,id:uint32(id)})}
    sourceBytes+=int64(len(p))
   }
   actualRows+=len(entries);d,e:=writeAuthSimilarityStageRun(stage,231,entries);must(e);descs=append(descs,d)
  }
  // Both paths retain the normal API's refusal for a mismatched recorded generation.
  for _,d:=range descs{
   _,e=stockAppendSimilarity2336(filepath.Join(stage,d.Name),230,d,nil);if e==nil{t.Fatal("stock generation mismatch")}
   _,e=appendAuthSimilarityRunEntries(filepath.Join(stage,d.Name),230,d,nil);if e==nil{t.Fatal("native generation mismatch")}
  }
  var canonical []authSimilarityEntry
  for _,d:=range descs{canonical,e=stockAppendSimilarity2336(filepath.Join(stage,d.Name),231,d,canonical);must(e)}
  var stockOut bytes.Buffer;must(writeAuthSimilarityRun(&stockOut,231,canonical))
  wantSHA:=sha256.Sum256(stockOut.Bytes())
  for rep:=0;rep<3;rep++{for j:=0;j<2;j++{
   arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now()
   var all []authSimilarityEntry
   for _,d:=range descs{
    var next []authSimilarityEntry
    if arm==0{next,e=stockAppendSimilarity2336(filepath.Join(stage,d.Name),231,d,all)}else{next,e=appendAuthSimilarityRunEntries(filepath.Join(stage,d.Name),231,d,all)}
    must(e);all=next
   }
   var out bytes.Buffer;must(writeAuthSimilarityRun(&out,231,all));if sha256.Sum256(out.Bytes())!=wantSHA||!bytes.Equal(out.Bytes(),stockOut.Bytes()){t.Fatal("exact destination bytes")}
   vr,e:=openAuthSimilarityRun(bytes.NewReader(out.Bytes()),int64(out.Len()));must(e);if vr.count!=uint32(actualRows){t.Fatal("exact merged count")}
   wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("actual_objects=%d source_bytes=%d postings=%d arm=%d rep=%d alloc=%d output=%d wall=%s",rows,sourceBytes,actualRows,arm,rep,after.TotalAlloc-before.TotalAlloc,out.Len(),wall)
  }}
  // Exercise the actual staging compaction and compare the complete output.
  report:=authSimilarityStageReport{Generation:231,Runs:descs}
  must(compactAuthSimilarityTail(stage,&report,actualRows))
  if len(report.Runs)!=1{t.Fatal("exact merged stage count",len(report.Runs))}
  merged,e:=os.ReadFile(filepath.Join(stage,report.Runs[0].Name));must(e)
  if !bytes.Equal(merged,stockOut.Bytes()){t.Fatal("native stage publication differs")}
 }
 v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
}
