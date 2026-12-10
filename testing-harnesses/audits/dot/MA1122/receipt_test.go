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
var ma1122Narrow atomic.Bool
var ma1122Used atomic.Uint64
func ma1122CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1122ParquetSingleColumn(t *testing.T){
 l:=newAuthLab(t)
 type span struct{a,n int}
 names:=[]string{"c512-snappy","c768-none","c12-snappy"}
 var all [][]byte;var loc, crossings [][]span
 for i,name:=range names{
  d,e:=os.ReadFile("../../ma1122/fixtures/"+name+".parquet");mustOK(t,e)
  k:=fmt.Sprintf("c%d.parquet",i);l.put(k,d)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true);mustOK(t,e)
  src:=l.s.newRepSource(root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("did not admit actual Parquet",name)}
  _,rec,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  probes:=[]span{};joint:=[]span{}
  for j,z:=range rec.Segs{
   if (z.Kind!=repPQSegData&&z.Kind!=repPQSegDict)||z.Total<8{continue}
   if j%3==1&&len(probes)<80{probes=append(probes,span{int(z.Off)+3,min(4096,int(z.Total-3))})}
   if len(joint)<16&&j+1<len(rec.Segs)&&rec.Segs[j+1].Total>0{
    joint=append(joint,span{int(z.Off+z.Total)-4,4+min(120,int(rec.Segs[j+1].Total))})
   }
  }
  if len(probes)<12||len(joint)<8{t.Fatal("not enough page variates",name,len(probes),len(joint))}
  for _,z:=range append(append([]span{},probes...),joint...){
   var a,b bytes.Buffer
   ma1122Narrow.Store(false)
   fa,e:=repPQdecodeRange(&a,rec,c.structuredGet,int64(z.a),int64(z.n),repStructuredParquetLimits());mustOK(t,e)
   ma1122Narrow.Store(true)
   fb,e:=repPQdecodeRange(&b,rec,c.structuredGet,int64(z.a),int64(z.n),repStructuredParquetLimits());mustOK(t,e)
   if fa!=fb||!bytes.Equal(a.Bytes(),b.Bytes())||!bytes.Equal(b.Bytes(),d[z.a:z.a+z.n]){t.Fatal("page bytes or physical stats differ",name,z,fa,fb)}
  }
  src.close()
  t.Logf("fixture=%s cols=%d page_samples=%d boundary_samples=%d",name,len(rec.Cols),len(probes),len(joint))
  mustOK(t,l.s.authPublish(&authRecord{SHA:sha256.Sum256(d),Size:int64(len(d)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}))
  all=append(all,d);loc=append(loc,probes);crossings=append(crossings,joint)
 }
 l.reclaim();read:=gf2SignedReader(t,l)
 check:=func(i int,z span){
  if b:=read(fmt.Sprintf("c%d.parquet",i),z.a,z.n);!bytes.Equal(b,all[i][z.a:z.a+z.n]){t.Fatal("signed read changed",i,z)}
 }
 defer ma1122Narrow.Store(false)
 for i,probes:=range loc{
  for _,z:=range probes[:12]{check(i,z)}
  for r,order:=range [][]bool{{false,true,false},{true,false,true},{false,true,false}}{
   for _,on:=range order{
    ma1122Narrow.Store(on);runtime.GC()
    used:=ma1122Used.Load()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);cc:=ma1122CPU()
    for j:=0;j<64;j++{check(i,probes[(j+r*11)%len(probes)])}
    cpu:=ma1122CPU()-cc;runtime.ReadMemStats(&b)
    n:=ma1122Used.Load()-used
    if (on&&i<2&&n!=64)||((!on||i>=2)&&n!=0){t.Fatal("selection not exercised",i,on,n)}
    t.Logf("i=%d r=%d single=%v hit=%d alloc=%d cpu=%d",i,r,on,n,b.TotalAlloc-a.TotalAlloc,cpu)
   }
  }
  ma1122Narrow.Store(true)
  for _,z:=range crossings[i]{check(i,z)}
  if !bytes.Equal(read(fmt.Sprintf("c%d.parquet",i),0,0),all[i]){t.Fatal("whole output changed",i)}
 }
 l.verifyOK("one-column serving")
 l.close()
}
