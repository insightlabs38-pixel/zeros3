package main
import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)

type ma2453Receipt struct{hashes [][32]byte; pageNames []string; extent int64}
func ma2453SnapHistory(t *testing.T,rep int,candidate bool)ma2453Receipt{
 root:=t.TempDir()
 s,e:=openStoreWithFeatures(root,true,true,false,false,false,storeResearch{snapshotPages:true});mustOK(t,e)
 defer func(){mustOK(t,s.Close())}()
 key:=sha256.Sum256([]byte("MA2453 fixed synthetic snapshot page signing seed"))
 mustOK(t,os.WriteFile(filepath.Join(root,"journal","metadata-page-key"),key[:],0600))
 const n=8192
 rows:=make([]snapshotEntryV1,n)
 for i:=range rows{
  k:=fmt.Sprintf("word/%08d",i)
  h:=sha256.Sum256([]byte(k))
  rows[i]=snapshotEntryV1{Key:k,ManifestUUID:"019ab000-0000-7000-8000-000000000001",ManifestSHA256:hex.EncodeToString(h[:]),Size:65536,ETag:"eec0ca5afe",ContentType:"text/plain"}
 }
 f:=s.buildSnapshotPages
 if candidate{f=s.ma2449BuildSnapshotPages}
 var wr ma2453Receipt
 olds:=make([]snapshotDescriptorV1,0,9)
 var times [2]int64
 var alloc [2]uint64
 runtime.GC()
 for generation:=range 9{
  if generation>0 {i:=(generation*911)%n;rows[i].Size+=int64(generation)}
  id:=fmt.Sprintf("019ab000-0000-7000-8000-%012x",2000+generation)
  v:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:id,SourceBucket:"b",SourcePrefix:"word/",CreatedAt:time.Unix(1700000000+int64(generation),0).UTC(),Entries:rows}
  wire,e:=encodeSnapshotDescriptor(v);mustOK(t,e)
  var a,b runtime.MemStats
  runtime.ReadMemStats(&a)
  start:=time.Now()
  frame,e:=f(v,wire);mustOK(t,e)
  s.snapshotMu.Lock();e=s.publishSnapshotFrame(id,frame);s.snapshotMu.Unlock();mustOK(t,e)
  elapsed:=time.Since(start)
  runtime.ReadMemStats(&b)
  lane:=0;if generation!=0{lane=1}
  times[lane]+=elapsed.Nanoseconds();alloc[lane]+=b.TotalAlloc-a.TotalAlloc
  wr.hashes=append(wr.hashes,sha256.Sum256(frame))
  snap:=v;snap.Entries=append([]snapshotEntryV1(nil),rows...)
  olds=append(olds,snap)
 }
 for _,i:=range []int{0,4,8}{
  want:=olds[i]
  got,raw,e:=s.readSnapshotFrame(want.SnapshotID);mustOK(t,e)
  enc,e:=encodeSnapshotDescriptor(want);mustOK(t,e)
  if got.SnapshotID!=want.SnapshotID||sha256.Sum256(raw)!=sha256.Sum256(enc){t.Fatal("historical frame changed",i)}
 }
 dir:=filepath.Join(root,snapshotPagesDir)
 files,e:=os.ReadDir(dir);mustOK(t,e)
 for _,fi:=range files{
  if !fi.Type().IsRegular(){continue}
  wr.pageNames=append(wr.pageNames,fi.Name())
  wr.extent+=allocatedBytes(filepath.Join(dir,fi.Name()))
 }
 if len(wr.pageNames)==0||len(wr.hashes)!=9{t.Fatal("did not publish history")}
 t.Logf("MA2453 row rep=%d reuse=%v cold_ns=%d incremental_ns=%d cold_alloc=%d incremental_alloc=%d pages=%d extents=%d",
  rep,candidate,times[0],times[1],alloc[0],alloc[1],len(wr.pageNames),wr.extent)
 return wr
}

func TestMA2453TrueIncrementalSnapshotFrames(t *testing.T){
 for r:=range 4{
  var out [2]ma2453Receipt
  for i:=range 2{mode:=(r+i)%2;out[mode]=ma2453SnapHistory(t,r,mode==1)}
  if !reflect.DeepEqual(out[0],out[1]){t.Fatal("cold and incremental publication artifacts changed")}
 }
}
