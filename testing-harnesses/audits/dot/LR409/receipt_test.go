package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "math/rand/v2"
 "os"
 "reflect"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func lr409CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
// Measure visible reachable capacities; no measured allocator or process RSS claim.
func lr409Charge(v reflect.Value) int64 {
 switch v.Kind(){
 case reflect.Pointer:
  if v.IsNil(){return 0}
  return int64(v.Elem().Type().Size())+lr409Charge(v.Elem())
 case reflect.Slice:
  sub:=v.Type().Elem()
  n:=int64(v.Cap())*int64(sub.Size())
  switch sub.Kind(){
  case reflect.Pointer,reflect.Struct,reflect.Slice,reflect.String:
   for i:=0;i<v.Len();i++{n+=lr409Charge(v.Index(i))}
  }
  return n
 case reflect.Struct:
  var n int64
  for i:=0;i<v.NumField();i++{n+=lr409Charge(v.Field(i))}
  return n
 case reflect.String:
  return int64(v.Len())
 }
 return 0
}
type lr409Entry struct{
 key [32]byte
 charge int64
 plan *repPQRecipe
}
type lr409Cache struct{
 cap,used,peak int64
 entries []lr409Entry
}
func (c *lr409Cache) get(key [32]byte)*repPQRecipe{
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
func (c *lr409Cache) insert(key [32]byte, p *repPQRecipe, charge int64) bool {
 if charge>c.cap||charge<=0{return false}
 for c.used+charge>c.cap{
  at:=len(c.entries)-1
  c.used-=c.entries[at].charge
  c.entries[at]=lr409Entry{}
  c.entries=c.entries[:at]
 }
 c.entries=append(c.entries,lr409Entry{})
 copy(c.entries[1:],c.entries)
 c.entries[0]=lr409Entry{key,charge,p}
 c.used+=charge
 c.peak=max(c.peak,c.used)
 return true
}
type lr409File struct {
 data []byte
 name string
 base *authRecord
 charge int64
}
type lr409Read struct { idx, offset, n int; hash [32]byte }
func TestLR409NativeTypedReuse(t *testing.T) {
 l:=newAuthLab(t)
 l.s.rep.hardCodecs.Store(true)
 var f []lr409File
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
  f=append(f,lr409File{data:b,name:n,base:base})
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
  f[i].charge=lr409Charge(reflect.ValueOf(r))+64 // include key and entry fields
  t.Logf("root=%d file=%s wire=%d charge=%d segs=%d",i,f[i].name,len(raw),f[i].charge,len(r.Segs))
  done()
 }
 for _,shape:=range []string{"one-pass","skewed","two-wide","mixed"}{
  var trace []lr409Read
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
   trace=append(trace,lr409Read{i,off,span,sha256.Sum256(b[off:off+span])})
  }
  best:=map[int]repPQRangeStats{}
  for round,order:=range [][]int64{{0,1<<18,2<<20,8<<20,0},{8<<20,0,2<<20,0,1<<18},{0,2<<20,1<<18,8<<20,0}}{
   for _,sz:=range order{
    h,n:=0,0
    c:=lr409Cache{cap:sz}
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);start:=time.Now();cpu:=lr409CPU()
    for k,p:=range trace{
     call,done:=open(p.idx)
     key:=f[p.idx].base.Root.Rep
     z:=c.get(key)
     if z!=nil{h++}else{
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
    dt,ct:=time.Since(start).Nanoseconds(),lr409CPU()-cpu;runtime.ReadMemStats(&b)
    if c.peak>sz{t.Fatal("unbounded cache",c.peak,sz)}
    t.Logf("shape=%s round=%d cap=%d n=%d hit=%d admit=%d peak=%d cpu=%d elapsed=%d alloc=%d",shape,round,sz,len(trace),h,n,c.peak,ct,dt,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 l.verifyOK("LR409")
 l.close()
}
