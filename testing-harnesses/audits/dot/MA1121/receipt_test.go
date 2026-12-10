package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "sync"
 "sync/atomic"
 "syscall"
 "testing"
)
var ma1121Inline atomic.Bool
var ma1121Used atomic.Uint64
func ma1121CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1121HardSinglePage(t *testing.T){
 t.Setenv("ZEROS3_PQ_WORKERS","4")
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 type probe struct {i,a,n int}
 var data [][]byte;var spots,rowSpans []probe
 files:=[]string{"ma1095/fixture/v2-brotli.parquet","ma1106/src/testdata/p7/pa_brotli_q6.parquet","ma1106/src/testdata/p7/pa_lz4_raw.parquet"}
 for i,file:=range files{
  d,e:=os.ReadFile("../../"+file);mustOK(t,e)
  k:=fmt.Sprintf("p%d.parquet",i);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not exact Parquet",i)}
  _,p,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  count,extent:=0,0
  for j,z:=range p.Segs{
   if (z.Kind!=repPQSegData&&z.Kind!=repPQSegDict)||z.Comp<repPQcompHard||z.Total<8{continue}
   if j+1<len(p.Segs)&&p.Segs[j+1].Total>0&&extent<6 {
    rowSpans=append(rowSpans,probe{i,int(z.Off+z.Total)-4,4+min(128,int(p.Segs[j+1].Total))})
    extent++
   }
   if count<24{
    spots=append(spots,probe{i,int(z.Off)+3,min(4096,int(z.Total-3))})
    count++
   }
  }
  src.close()
  if count==0{t.Fatalf("source %d has no native hard pages",i)}
  t.Logf("file=%d bytes=%d exact_hard_singles=%d straddles=%d",i,len(d),count,extent)
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,d)
 }
 l.reclaim();read:=gf2SignedReader(t,l)
 check:=func(z probe){
  if b:=read(fmt.Sprintf("p%d.parquet",z.i),z.a,z.n);!bytes.Equal(b,data[z.i][z.a:z.a+z.n]){t.Fatal("signed hard page differs",z)}
 }
 for _,z:=range append(append([]probe{},spots...),rowSpans...){check(z)}
 defer ma1121Inline.Store(false)
 for r,order:=range [][]bool{{false,true,false},{true,false,true},{false,true,false}}{
  for _,inline:=range order{
   ma1121Inline.Store(inline);runtime.GC()
   used:=ma1121Used.Load()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);cc:=ma1121CPU()
   for pass:=0;pass<3;pass++{for i:=range spots{check(spots[(i+r*7)%len(spots)])}}
   cpu:=ma1121CPU()-cc
   runtime.ReadMemStats(&b)
   n:=3*len(spots)
   got:=ma1121Used.Load()-used
   if inline&&got!=uint64(n)||!inline&&got!=0{t.Fatal("incorrect fast-path routing",got,n)}
   t.Logf("r=%d inline=%v n=%d inline_seen=%d cpu=%d alloc=%d",r,inline,n,got,cpu,b.TotalAlloc-a.TotalAlloc)
  }
 }
 ma1121Inline.Store(true)
 var ready sync.WaitGroup
 for worker:=0;worker<8;worker++{
  ready.Add(1)
  go func(){
   defer ready.Done()
   for j:=0;j<8;j++{
    z:=spots[(worker*11+j)%len(spots)]
    if b:=read(fmt.Sprintf("p%d.parquet",z.i),z.a,z.n);!bytes.Equal(b,data[z.i][z.a:z.a+z.n]){t.Errorf("concurrent hard range differs: %+v",z)}
   }
  }()
 }
 ready.Wait()
 for _,z:=range rowSpans{check(z)}
 for i,d:=range data{if !bytes.Equal(read(fmt.Sprintf("p%d.parquet",i),0,0),d){t.Fatal("whole file differs",i)}}
 l.verifyOK("hard isolated range and whole")
 if len(repPQreplayTokens)!=0{t.Fatal("hard replay token leaked")}
 l.close()
}
