package main
import(
 "bytes"
 "maps"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

var ma2517Result syncPlan

func TestMA2517FusedScanExact(t *testing.T){
 root:=t.TempDir()
 for k,d:=range map[string][]byte{
  "empty":nil,
  "tiny":[]byte("small content"),
  "repeated":bytes.Repeat([]byte{3},16*(1<<20)),
  "varied":genRandomBytes(8671,1<<20),
 }{mustOK(t,os.WriteFile(filepath.Join(root,k),d,0o644))}
 for _,lane:=range []struct{label,path string}{
  {"empty",filepath.Join(root,"empty")},{"tiny",filepath.Join(root,"tiny")},
  {"repeated",filepath.Join(root,"repeated")},{"varied",filepath.Join(root,"varied")},
  {"curl",filepath.Join(os.Getenv("MA2517_CORPUS"),"curl-8.24.0.tar.gz")},
  {"cmake",filepath.Join(os.Getenv("MA2517_CORPUS"),"cmake-4.3.6.tar.gz")},
 }{
  st,e:=os.Stat(lane.path);mustOK(t,e)
  chunks,total,e:=scanLocalFileForSync(lane.path);mustOK(t,e)
  original:=buildSyncPlan(chunks,total)
  candidate,e:=scanTypedLocalSyncPlan(lane.path,st.Size());mustOK(t,e)
  if !reflect.DeepEqual(original.ordered,candidate.ordered)||!reflect.DeepEqual(original.unique,candidate.unique)||
   !maps.Equal(original.offsetBySHA,candidate.offsetBySHA)||original.logicalBytes!=candidate.logicalBytes{
   t.Fatalf("typed plan differs: %s",lane.label)
  }
  for _,size:=range []int64{0,1<<40,-1} {
   p,e:=scanTypedLocalSyncPlan(lane.path,size);mustOK(t,e)
   if !reflect.DeepEqual(original,p){t.Fatalf("capacity hint changes result: %s %d",lane.label,size)}
  }
  for rep:=range 3 {
   for j:=range 3{
    arm:=(rep+j)%3
    b:=testing.Benchmark(func(b *testing.B){
     for b.Loop(){
      if arm==2{ma2517Result,e=scanTypedLocalSyncPlan(lane.path,st.Size())}else{
       var cs []syncLocalChunk
       var n int64
       cs,n,e=scanLocalFileForSync(lane.path)
       ma2517Result=buildSyncPlan(cs,n)
      }
      if e!=nil{b.Fatal(e)}
     }
    })
    t.Logf("MA2517 lane=%s rep=%d arm=%d refs=%d ns=%d bytes=%d allocs=%d",lane.label,rep,arm,len(candidate.ordered),b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
   }
  }
 }
 if p,e:=scanTypedLocalSyncPlan(filepath.Join(root,"no-such"),10);e==nil||p.ordered!=nil {t.Fatal("missing path accepted")}
}
