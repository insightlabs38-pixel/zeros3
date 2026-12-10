package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)
func lr415CPU() int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestLR415SSTTypedHotRanges(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 type fixture struct{path string;b []byte;ar *authRecord}
 var fx []fixture
 for i,n:=range []string{"wide_plain.sst","wide_snappy.sst","rocksdb_lz4hc_small.sst"}{
  b,e:=os.ReadFile("../../ma866/data/"+n);mustOK(t,e)
  key:=fmt.Sprintf("t%d.sst",i);l.put(key,b)
  root,_,e:=l.s.repConstructAt(l.man(key),nil,nil,0,true);mustOK(t,e)
  ar:=&authRecord{SHA:sha256.Sum256(b),Size:int64(len(b)),Gen:1,Form:authFormRep,Root:root,Sketch:make([]uint64,16)}
  mustOK(t,l.s.authPublish(ar))
  fx=append(fx,fixture{n,b,ar})
 }
 l.reclaim()
 for _,f:=range fx {
  open:=func()(*repCall,func()){
   src:=l.s.newRepSource(f.ar.Root.Descs,nil)
   c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(f.ar.Root.Rep);mustOK(t,e)
   if c.Rep.Kind!=repKindSST{t.Fatal("not native SST",f.path)}
   return c,src.close
  }
  c,done:=open()
  raw,e:=repSCsstRecipe(c);mustOK(t,e)
  rec,e:=repSSParseRecipe(raw,repStructuredSSTLimits());mustOK(t,e)
  done()
  p,q:=make([]int64,len(rec.Blocks)+1),make([]int64,len(rec.Blocks)+1)
  for i,bl:=range rec.Blocks{p[i+1]=p[i]+int64(bl.CSize)+repSStrailerLen;q[i+1]=q[i]+int64(bl.Entries)}
  t.Logf("file=%s blocks=%d groups=%d wire=%d prefix_sidecar_bytes=%d",f.path,len(rec.Blocks),len(rec.Groups),len(raw),8*(len(p)+len(q)))
  type sample struct{off,n int64; hash [32]byte}
  var checks []sample
  for i:=0;i<36;i++ {
   at:=int64((i*72571+619)%len(f.b));if i==0{at=0};if i==35{at=int64(len(f.b)-41)}
   n:=min(int64(4096),int64(len(f.b))-at)
   checks=append(checks,sample{at,n,sha256.Sum256(f.b[at:at+n])})
  }
  ref:=map[int]repSSRangeStats{}
  for round,order:=range [][]int{{0,1,2,3,0},{3,0,2,0,1},{0,2,1,3,0}}{
   for _,m:=range order{
    var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now();cpu:=lr415CPU()
    for i,k:=range checks{
     c,done:=open();var st repSSRangeStats
     if m<2{
      v,x,e:=func()([]byte,repSSRangeStats,error){
       if m==0{
        raw,e:=repSCsstRecipe(c);if e!=nil{return nil,repSSRangeStats{},e}
        var b bytes.Buffer
        s,e:=repSSDecodeRange(&b,raw,c.structuredGet,k.off,k.n,repStructuredSSTLimits());return b.Bytes(),s,e
       }
       return repSCReadSSTRange(c,k.off,k.n)
      }()
      mustOK(t,e);st=x
      if sha256.Sum256(v)!=k.hash{t.Fatal("fresh SST range differs",f.path,i,m)}
     }else{
      var out bytes.Buffer
      var e error
      if m==2{st,e=repSSdecodeParsedRange(&out,rec,c.structuredGet,k.off,k.n,repStructuredSSTLimits())}else{
       st,e=lr415SavedRange(&out,rec,c.structuredGet,k.off,k.n,repStructuredSSTLimits(),p,q)
      }
      mustOK(t,e)
      if sha256.Sum256(out.Bytes())!=k.hash{t.Fatal("cached SST range differs",f.path,i,m)}
     }
     done()
     if old,ok:=ref[i];ok&&old!=st{t.Fatal("SST physical replay stats changed",f.path,i,m)}
     ref[i]=st
    }
    ns,ct:=time.Since(start).Nanoseconds(),lr415CPU()-cpu;runtime.ReadMemStats(&b)
    t.Logf("file=%s r=%d m=%d ranges=%d ns=%d cpu=%d alloc=%d",f.path,round,m,len(checks),ns,ct,b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
 l.verifyOK("LR415")
 l.close()
}
