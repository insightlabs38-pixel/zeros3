package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
)
var ma1123Reuse, ma1123Count atomic.Bool
var ma1123Rows atomic.Uint64
func ma1123CPU()int64{
 var t syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&t)!=nil{return 0}
 return int64(t.Utime.Sec+t.Stime.Sec)*1e9+int64(t.Utime.Usec+t.Stime.Usec)*1000
}
func TestMA1123ReuseProjected(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 var data [][]byte
 for i,file:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma1095/fixture/v2-brotli.parquet"}{
  d,e:=os.ReadFile("../../"+file);mustOK(t,e)
  k:=fmt.Sprintf("p%d.parquet",i);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not native Parquet",i)}
  _,p,e:=repSCparseParquetLayout(c,true);mustOK(t,e)
  counts:=[2]uint64{}
  for j:=0;j<24;j++{
   a:=(j*99247+87)%(len(d)-4096)
   var before,after bytes.Buffer
   ma1123Count.Store(true);ma1123Rows.Store(0);ma1123Reuse.Store(false)
   s,e:=repPQdecodeRange(&before,p,c.structuredGet,int64(a),4096,repStructuredParquetLimits());mustOK(t,e)
   counts[0]+=ma1123Rows.Swap(0);ma1123Reuse.Store(true)
   v,e:=repPQdecodeRange(&after,p,c.structuredGet,int64(a),4096,repStructuredParquetLimits());mustOK(t,e)
   counts[1]+=ma1123Rows.Swap(0);ma1123Count.Store(false)
   if s!=v||!bytes.Equal(before.Bytes(),after.Bytes())||!bytes.Equal(after.Bytes(),d[a:a+4096]){t.Fatal("range bytes or fetch stats differ",i,j)}
  }
  if counts[1]>=counts[0]{t.Fatal("not reusing projected rows",i,counts)}
  t.Logf("i=%d local_ranges=24 row_reads_control=%d row_reads_reuse=%d",i,counts[0],counts[1])
  src.close()
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  data=append(data,d)
 }
 l.reclaim();read:=gf2SignedReader(t,l);cache:=l.s.repCache()
 cache.mu.Lock();old:=cache.max;cache.max=2<<20;cache.mu.Unlock()
 defer func(){ma1123Reuse.Store(false);ma1123Count.Store(false);cache.purge();cache.mu.Lock();cache.max=old;cache.mu.Unlock()}()
 check:=func(i,a,n int){
  if p:=read(fmt.Sprintf("p%d.parquet",i),a,n);!bytes.Equal(p,data[i][a:a+n]){t.Fatal("signed row reuse differs",i,a,n)}
 }
 for i:=range data{check(i,123,4096)}
 for i,d:=range data{
  for r,order:=range [][]bool{{false,true,false},{true,false,true},{false,true,false},{true,false,true}}{
   for _,on:=range order{
    ma1123Reuse.Store(on);runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);cc:=ma1123CPU()
    for j:=0;j<36;j++{check(i,(88+j*99247+r*17)%(len(d)-4096),4096)}
    cpu:=ma1123CPU()-cc;runtime.ReadMemStats(&b)
    t.Logf("i=%d r=%d reuse=%v alloc=%d cpu=%d",i,r,on,b.TotalAlloc-a.TotalAlloc,cpu)
   }
  }
  ma1123Reuse.Store(true)
  if !bytes.Equal(read(fmt.Sprintf("p%d.parquet",i),0,0),d){t.Fatal("whole output differs",i)}
 }
 l.verifyOK("reusing the validated projected segment")
 l.close()
}
