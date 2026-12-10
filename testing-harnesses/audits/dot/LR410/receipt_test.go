package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "os"
 "reflect"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func lr410CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
// Count backing regions once, even when many parsed page headers are slices
// inside the same raw recipe. Sizes are reachable capacity, not allocator RSS.
type lr410Span struct{lo,hi uintptr}
type lr410ChargeMap struct{ spans []lr410Span; walked map[uintptr]bool; stringBytes int64 }
func (c *lr410ChargeMap) span(lo,n uintptr) {
 if lo!=0&&n>0 {c.spans=append(c.spans,lr410Span{lo,lo+n})}
}
func (c *lr410ChargeMap) trace(v reflect.Value) {
 switch v.Kind(){
 case reflect.Pointer:
  if v.IsNil(){return}
  p:=v.Pointer()
  c.span(p,v.Elem().Type().Size())
  if !c.walked[p]{c.walked[p]=true;c.trace(v.Elem())}
 case reflect.Slice:
  if v.Cap()==0{return}
  sub:=v.Type().Elem()
  c.span(v.Pointer(),uintptr(v.Cap())*sub.Size())
  switch sub.Kind(){
  case reflect.Pointer,reflect.Struct,reflect.Slice,reflect.String:
   for i:=0;i<v.Len();i++{c.trace(v.Index(i))}
  }
 case reflect.Struct:
  for i:=0;i<v.NumField();i++{c.trace(v.Field(i))}
 case reflect.String:
  c.stringBytes+=int64(v.Len())
 }
}
func lr410Charge(r *repPQRecipe,raw []byte) int64 {
 c:=lr410ChargeMap{walked:map[uintptr]bool{}}
 c.trace(reflect.ValueOf(r))
 // Treat the entire original joined raw allocation as retained if any typed
 // slice points inside it, even if a prefix isn't visible in that typed slice.
 if cap(raw)>0{
  lo:=reflect.ValueOf(raw).Pointer()
  hi:=lo+uintptr(cap(raw))
  for _,q:=range c.spans{
   if q.lo>=lo&&q.lo<hi{c.span(lo,uintptr(cap(raw)));break}
  }
 }
 slices.SortFunc(c.spans,func(a,b lr410Span)int{
  if a.lo<b.lo{return -1};if a.lo>b.lo{return 1};return 0
 })
 var end uintptr
 n:=c.stringBytes
 for _,r:=range c.spans{
  if r.hi<=end{continue}
  n+=int64(r.hi-max(r.lo,end))
  end=r.hi
 }
 return n
}

func lr410Heap(t *testing.T,c *repCall) int64 {
 const copies=12
 held:=make([]*repPQRecipe,copies)
 var a,b runtime.MemStats
 runtime.GC();runtime.ReadMemStats(&a)
 for i:=range held{_,r,e:=repSCparseParquetRecipe(c);mustOK(t,e);held[i]=r}
 runtime.GC();runtime.ReadMemStats(&b)
 runtime.KeepAlive(held)
 return max(0,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/copies)
}

type lr410Entry struct{
 key [32]byte
 charge int64
 plan *repPQRecipe
}
type lr410Cache struct{
 cap,used,peak int64
 entries []lr410Entry
}
func (c *lr410Cache) get(key [32]byte)*repPQRecipe{
 for i:=range c.entries{
  if c.entries[i].key==key{
   e:=c.entries[i]
   copy(c.entries[1:i+1],c.entries[:i])
   c.entries[0]=e
   return e.plan
  }
 }
 return nil
}
func (c *lr410Cache) insert(key [32]byte, p *repPQRecipe, charge int64) bool {
 if charge>c.cap||charge<=0{return false}
 for c.used+charge>c.cap{
  at:=len(c.entries)-1
  c.used-=c.entries[at].charge
  c.entries[at]=lr410Entry{}
  c.entries=c.entries[:at]
 }
 c.entries=append(c.entries,lr410Entry{})
 copy(c.entries[1:],c.entries)
 c.entries[0]=lr410Entry{key,charge,p}
 c.used+=charge
 c.peak=max(c.peak,c.used)
 return true
}
type lr410File struct {
 data []byte
 name string
 base *authRecord
 charge int64
 parseCPU int64
}
type lr410Read struct { idx, offset, n int; hash [32]byte }
func TestLR410NativeTypedReuse(t *testing.T) {
 l:=newAuthLab(t)
 l.s.rep.hardCodecs.Store(true)
 var f []lr410File
 names:=[]string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet",
 "ma863/data/pa_rg500.parquet","ma863/source/testdata/p7/pa_brotli_q6.parquet",
 "ma863/source/testdata/p7/pa_lz4_raw.parquet","ma1089/fixtures/wide-v2-snappy.parquet",
 "ma1080/fixtures/datapage_v2.snappy.parquet"}
 for i,n:=range names{
  b,e:=os.ReadFile("../../"+n);mustOK(t,e)
  key:=fmt.Sprintf("k%d.parquet",i);l.put(key,b)
  m:=l.man(key)
  root,_,e:=l.s.repConstructAt(m,nil,nil,0,true);mustOK(t,e)
  base:=&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}
  mustOK(t,l.s.authPublish(base))
  f=append(f,lr410File{data:b,name:n,base:base})
 }
 l.reclaim()
 open:=func(i int)(*repCall,func()){
  b:=f[i].base
  src:=l.s.newRepSource(b.Root.Descs,nil)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(b.Root.Rep);mustOK(t,e)
  if c.Rep.Kind!=repKindParquet{t.Fatal("not Parquet",f[i].name)}
  return c,src.close
 }
 for i:=range f{
  c,done:=open(i)
  raw,r,e:=repSCparseParquetRecipe(c);mustOK(t,e)
  f[i].charge=lr410Charge(r,raw)+64 // include key and entry fields
  first:=lr410CPU()
  for j:=0;j<12;j++{
   _,q,e:=repSCparseParquetRecipe(c);mustOK(t,e)
   if len(q.Segs)!=len(r.Segs){t.Fatal("inconsistent recipe parse")}
  }
  f[i].parseCPU=(lr410CPU()-first)/12
  heap:=lr410Heap(t,c)
  t.Logf("root=%d file=%s wire=%d charge=%d heap=%d segs=%d parse_cpu_ns=%d",i,f[i].name,len(raw),f[i].charge,heap,len(r.Segs),f[i].parseCPU)
  done()
 }
 for _,shape:=range []string{"one-pass","skewed","two-wide","mixed"}{
  var trace []lr410Read
  r:=rand.New(rand.NewPCG(72148,315))
  for j:=0;j<96;j++{
   i:=j%len(f)
   switch shape{
   case "one-pass":if j>=len(f){continue}
   case "skewed":if j%7!=0{i=0}
   case "two-wide":if j%6!=0{i=j%2}
   }
   b:=f[i].data;off:=r.IntN(len(b));span:=min(4096,len(b)-off)
   if j%11==0{span=min(32768,len(b)-off)}
   trace=append(trace,lr410Read{i,off,span,sha256.Sum256(b[off:off+span])})
  }
  best:=map[int]repPQRangeStats{}
  for round,order:=range [][]int64{{0,1<<18,2<<20,8<<20,0},{8<<20,0,2<<20,0,1<<18},{0,2<<20,1<<18,8<<20,0}}{
   for _,sz:=range order{
    h,n:=0,0
    var avoided int64
    c:=lr410Cache{cap:sz}
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=lr410CPU()
    for k,p:=range trace{
     call,done:=open(p.idx)
     key:=f[p.idx].base.Root.Rep
     z:=c.get(key)
     if z!=nil{h++;avoided+=f[p.idx].parseCPU}else{
      var e error
      _,z,e=repSCparseParquetRecipe(call);mustOK(t,e)
      if c.insert(key,z,f[p.idx].charge){n++}
     }
     hsh:=sha256.New()
     st,e:=repPQdecodeRange(hsh,z,call.structuredGet,int64(p.offset),int64(p.n),repStructuredParquetLimits())
     mustOK(t,e)
     if !bytes.Equal(p.hash[:],hsh.Sum(nil)){t.Fatal("exact reconstruction changed",shape,k,sz)}
     if ref,ok:=best[k];ok&&ref!=st{t.Fatal("component/page receipt differs",shape,k,sz)}
     best[k]=st
     done()
    }
    dt,ct:=time.Since(start).Nanoseconds(),lr410CPU()-cpu;runtime.ReadMemStats(&b)
    if c.peak>sz{t.Fatal("unbounded cache",c.peak,sz)}
    t.Logf("shape=%s round=%d cap=%d n=%d hit=%d admit=%d peak=%d cpu=%d elapsed=%d alloc=%d modeled_parse_ns=%d",shape,round,sz,len(trace),h,n,c.peak,ct,dt,b.TotalAlloc-a.TotalAlloc,avoided)
   }
  }
 }
 l.verifyOK("LR409")
 l.close()
}

func TestLR410AliasAccounting(t *testing.T) {
 raw:=make([]byte,128<<10)
 other:=make([]byte,333)
 r:=&repPQRecipe{Segs:make([]repPQSeg,3458)}
 for i:=range r.Segs{
  r.Segs[i].Hdr=raw[i:i+17]
  r.Segs[i].Frame=other[i%38:i%38+31]
 }
 a:=reflect.TypeOf(*r).Size()+uintptr(cap(r.Segs))*reflect.TypeOf(repPQSeg{}).Size()+uintptr(cap(raw)+cap(other))
 if got:=lr410Charge(r,raw);got!=int64(a){t.Fatalf("counted same backing again: got %d want %d",got,a)}
}
