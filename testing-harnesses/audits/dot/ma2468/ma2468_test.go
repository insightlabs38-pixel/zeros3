package main
import(
 "bytes"
 "compress/gzip"
 "encoding/json"
 "crypto/sha256"
 "slices"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestMA2468FullVerify(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall:=smallObjectSegments; smallObjectSegments=false
 defer func(){smallObjectSegments=oldSmall;ma2468Mode=0}()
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
  for rep:=range 3{for j:=range 4{
   mode:=(rep+j)%4;ma2468Mode=mode
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   t0:=time.Now()
   got,e:=s.Verify(true)
   d:=time.Since(t0)
   runtime.ReadMemStats(&b)
   mustOK(t,e);if !got.OK()||got.CurrentRootCount!=count{t.Fatalf("wrong Verify result: %+v",got)}
   raw,e:=json.Marshal(got);mustOK(t,e);if base==nil{base=raw};if !bytes.Equal(raw,base){t.Fatal("report changed")}
   t.Logf("MA2468 full lane=%s rep=%d mode=%d ms=%.3f bytes=%d allocs=%d",lane,rep,mode,float64(d)/float64(time.Millisecond),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
  }}
 })}
}

func TestMA2468SerialAndParallelReports(t *testing.T) {
 ma2468Mode=3
 defer func(){ma2468Mode=0}()
 // Healthy histories and the pinned incumbent's consistency tests exercise
 // real ordered report paths, including planned uses of a failed read.
 t.Run("plan",TestDF87WholePlanCoversEveryReference)
 t.Run("logical",TestDF87WholeLogicalDamageEqualsIncumbent)
 t.Run("reread",TestDF87WholeDamageAfterScanEqualsIncumbent)
}

func TestMA2468WindowPlan(t *testing.T) {
 g1CDCSpecific(t,"layout")
 oldSmall:=smallObjectSegments;smallObjectSegments=false
 defer func(){smallObjectSegments=oldSmall;ma2468Mode=0}()
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 mustOK(t,s.CreateBucket("b"))
 tbl:=newDigestTable(32)
 input:=make([][]byte,32)
 for i:=range input{
  v:=[]byte(fmt.Sprintf("native short chunk for bounded read slots %04d",i));input[i]=v
  sum:=sha256.Sum256(v);tbl.put(sum,int64(len(v)))
  _,e=s.PutObject("b",fmt.Sprintf("k%04d",i),v,"application/octet-stream",nil);mustOK(t,e)
  got,e:=s.casReadH(sum,nil,nil);mustOK(t,e);if !bytes.Equal(got,v){t.Fatal("source chunk differs")}
 }
 s.sealSegments()
 const n=8192
 for _,bud:=range []int64{-1,384,1<<20}{for _,workers:=range []int{1,2,4}{
  m:=make([]wholeMember,n)
  for j:=range m{
   a,b:=j%len(input),(j*3+5)%len(input)
   v:=slices.Concat(input[a],input[b])
   m[j]=wholeMember{k:int32(j),refs:[]uint32{uint32(a),uint32(b)},want:sha256.Sum256(v),total:int64(len(v))}
  }
  var p *wholePlan
  if bud>=0{p=planWhole(tbl,m,s.wholeOrder(tbl,m),bud)} else {
   // Local physical addressing is intentionally shared to keep a portable
   // fixture tiny; this control serializes two real reads per manifest.
   p=&wholePlan{}
   for j,x:=range m{for _,r:=range x.refs{
    p.seqM=append(p.seqM,uint32(j));p.seqR=append(p.seqR,int32(len(p.reads)))
    p.uses=append(p.uses,1);p.reads=append(p.reads,r)
   }}
  }
  for rep:=range 2{for k:=range 4{
   mode:=(rep+k)%4;ma2468Mode=mode
   runtime.GC()
   var before,after runtime.MemStats;runtime.ReadMemStats(&before)
   start:=time.Now()
   s.runWhole(tbl,m,p,workers,func(j int,kind,detail string){t.Errorf("%d %s %s",j,kind,detail)})
   ns:=time.Since(start).Nanoseconds()
   runtime.ReadMemStats(&after)
   t.Logf("MA2468 native budget=%d workers=%d rep=%d mode=%d reads=%d ns=%d bytes=%d allocs=%d",bud,workers,rep,mode,len(p.reads),ns,after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)
  }}
 }}
}
