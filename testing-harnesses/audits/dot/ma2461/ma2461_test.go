package main
import(
 "bytes"
 "compress/gzip"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "testing"
 "time"
)
func TestMA2461SamePlan(t *testing.T){
 ma2461Mode=2;defer func(){ma2461Mode=0}()
 for seed:=int64(0);seed<192;seed++{
  dt,ms,at:=ma2460Input("random",1+int(seed%53),1+int(seed%71),seed)
  for _,b:=range []int64{0,1<<14,1<<17,1<<20,64<<20}{
   if want,got:=ma2461Stock(dt,ms,at,b),planWhole(dt,ms,at,b);!reflect.DeepEqual(want,got){t.Fatal("different plan",seed,b)}
  }
 }
 for _,f:=range []struct {name string;n,w int;b int64}{
   {"stable",32,1024,64<<20},{"pressure",4093,256,1<<20},{"unique",32768,128,64<<20},
 } {
  dt,ms,at:=ma2460Input(f.name,f.n,f.w,0)
  if want,got:=ma2461Stock(dt,ms,at,f.b),planWhole(dt,ms,at,f.b);!reflect.DeepEqual(want,got){t.Fatal("different wide plan",f.name)}
 }
}
func TestMA2461PairedPlans(t *testing.T){
 defer func(){ma2461Mode=0}()
 for _,f:=range []struct {name string;n,w int;b int64}{
   {"stable",32,1024,64<<20},{"pressure",4093,256,1<<20},{"unique",32768,128,64<<20},
 } {
  dt,ms,at:=ma2460Input(f.name,f.n,f.w,0)
  for rep:=range 6{for j:=range 3{
   mode:=(rep+j)%3
   ma2461Mode=mode
   b:=testing.Benchmark(func(b *testing.B){
    b.ReportAllocs()
    for b.Loop(){_ = planWhole(dt,ms,at,f.b)}
   })
   t.Logf("MA2461 method lane=%s rep=%d mode=%d ns=%d bytes=%d allocs=%d",f.name,rep,mode,b.NsPerOp(),b.AllocedBytesPerOp(),b.AllocsPerOp())
  }}
 }
}
func TestMA2461FullVerify(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall:=smallObjectSegments; smallObjectSegments=false
 defer func(){smallObjectSegments=oldSmall;ma2461Mode=0}()
 f,e:=os.Open(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-1.28.3.tar.gz"));mustOK(t,e)
 g,e:=gzip.NewReader(f);mustOK(t,e)
 seed:=make([]byte,512<<10);_,e=io.ReadFull(g,seed);mustOK(t,e);mustOK(t,g.Close());mustOK(t,f.Close())
 for _,lane:=range []string{"nginx-shared","generated-distinct"}{t.Run(lane,func(t *testing.T){
  s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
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
  var base []byte
  for rep:=range 4{for j:=range 3{
   mode:=(rep+j)%3;ma2461Mode=mode
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   t0:=time.Now()
   got,e:=s.Verify(true)
   d:=time.Since(t0)
   runtime.ReadMemStats(&b)
   mustOK(t,e);if !got.OK()||got.CurrentRootCount!=count{t.Fatalf("wrong Verify result: %+v",got)}
   raw,e:=json.Marshal(got);mustOK(t,e);if base==nil{base=raw};if !bytes.Equal(raw,base){t.Fatal("report changed")}
   t.Logf("MA2461 full lane=%s rep=%d mode=%d ms=%.3f bytes=%d allocs=%d",lane,rep,mode,float64(d)/float64(time.Millisecond),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
  }}
 })}
}
