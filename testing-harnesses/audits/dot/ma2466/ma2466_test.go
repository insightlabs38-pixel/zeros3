package main
import(
 "bytes"
 "compress/gzip"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestMA2466FullVerify(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall:=smallObjectSegments; smallObjectSegments=false
 defer func(){smallObjectSegments=oldSmall;ma2466Mode=0}()
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 g,e:=gzip.NewReader(f);mustOK(t,e)
 seed:=make([]byte,280<<10);_,e=io.ReadFull(g,seed);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
 for _,lane:=range []string{"nginx-shared","generated-distinct"}{t.Run(lane,func(t *testing.T){
  s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
  mustOK(t,s.CreateBucket("b"))
  count:=512
  for i:=range count{
   var v []byte
   if lane=="nginx-shared" {
    v=bytes.Clone(seed)
    if i%4!=0 {copy(v[256<<10:],b4Body(246100+i,100))}
   } else {v=b4Body(246100+i,len(seed))}
   _,e=s.PutObject("b",fmt.Sprintf("obj%04d",i),v,"application/octet-stream",nil);mustOK(t,e)
  }
  s.sealSegments()
  var base []byte
  for rep:=range 5{for j:=range 3{
   mode:=(rep+j)%3;ma2466Mode=mode
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   t0:=time.Now()
   got,e:=s.Verify(true)
   d:=time.Since(t0)
   runtime.ReadMemStats(&b)
   mustOK(t,e);if !got.OK()||got.CurrentRootCount!=count{t.Fatalf("wrong Verify result: %+v",got)}
   raw,e:=json.Marshal(got);mustOK(t,e);if base==nil{base=raw};if !bytes.Equal(raw,base){t.Fatal("report changed")}
   t.Logf("MA2466 full lane=%s rep=%d mode=%d ms=%.3f plan_ns=%d bytes=%d allocs=%d",lane,rep,mode,float64(d)/float64(time.Millisecond),ma2466PlanNS,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
  }}
 })}
}

func TestMA2466NativeReports(t *testing.T) {
 ma2466Mode=2
 defer func(){ma2466Mode=0}()
 t.Run("plan",TestDF87WholePlanCoversEveryReference)
 t.Run("logical",TestDF87WholeLogicalDamageEqualsIncumbent)
 t.Run("reread",TestDF87WholeDamageAfterScanEqualsIncumbent)
}
