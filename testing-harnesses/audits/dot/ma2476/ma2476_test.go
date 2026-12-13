package main
import(
 "bytes"
 "compress/gzip"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sync/atomic"
 "runtime"
 "testing"
 "time"
)
func TestMA2476FullVerify(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall:=smallObjectSegments; smallObjectSegments=false
 defer func(){smallObjectSegments=oldSmall;ma2476Reuse=false}()
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 g,e:=gzip.NewReader(f);mustOK(t,e)
 seed:=make([]byte,512<<10);_,e=io.ReadFull(g,seed);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
 for _,lane:=range []string{"nginx-shared","generated-distinct"}{t.Run(lane,func(t *testing.T){
  s,e:=OpenStore(t.TempDir());mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  count:=96
  for i:=range count{
   var v []byte
   if lane=="nginx-shared" {
    v=bytes.Clone(seed)
    if i%4!=0 {copy(v[256<<10:],b4Body(246100+i,100))}
   } else {v=b4Body(246100+i,len(seed))}
   _,e=s.PutObject("b",fmt.Sprintf("obj%04d",i),v,"application/octet-stream",nil);mustOK(t,e)
  }
  s.sealSegments()
  mustOK(t,s.Close())
  dir:=s.root
  if lane=="nginx-shared"{
   _,e=repackStore(dir,repackOptions{TargetBytes:4<<20,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
  }
  s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
  var total atomic.Uint64
  var base []byte
  for rep:=range 4{for j:=range 3{
   mode:=(rep+j)%3;ma2476Reuse=(mode==2)
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   avoid:=ma2476Avoided.Load()
   t0:=time.Now()
   got,e:=s.Verify(true)
   d:=time.Since(t0)
   runtime.ReadMemStats(&b)
   mustOK(t,e);if !got.OK()||got.CurrentRootCount!=count{t.Fatalf("wrong Verify result: %+v",got)}
   raw,e:=json.Marshal(got);mustOK(t,e);if base==nil{base=raw};if !bytes.Equal(raw,base){t.Fatal("report changed")}
   reused:=ma2476Avoided.Load()-avoid
   if mode==2{total.Add(reused)} else if reused!=0{t.Fatal("stock unexpectedly reuses scratch")}
   t.Logf("MA2476 full lane=%s rep=%d mode=%d ms=%.3f bytes=%d allocs=%d avoided_stored_bytes=%d",lane,rep,mode,float64(d)/float64(time.Millisecond),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,reused)
  }}
  if lane=="nginx-shared"&&total.Load()==0{t.Fatal("expected compressed block reads")}
 })}
}
