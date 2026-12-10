package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)
var ma1080Mode atomic.Int64
func ma1089CPU() int64 {
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
type ma1089Leaf struct{ class string; id [32]byte }
func TestMA1089ArchiveAndReplay(t *testing.T) {
 for _,name:=range []string{"wide-v1-none","wide-v2-snappy","real-column-holdout"} {
  b,e:=os.ReadFile("../fixtures/"+name+".parquet");mustOK(t,e)
  l:=newAuthLab(t);l.put("obj.parquet",b)
  ma1080Mode.Store(0)
  p:=l.migrate(AuthPolicy{Strategy:"forced",AllowRep:true,MinSaving:-10,MinObject:1,MinRepGroup:1})
  if len(p.Plans)!=1||p.Plans[0].Form!="rep"{t.Fatal("not archived as representation",name)}
  ah,e:=l.s.authLoad(sha256.Sum256(b));mustOK(t,e)
  var bytes0 []byte
  var leaves0 []ma1089Leaf
  var stats0 repPQStats
  var whole0 repPQRangeStats
  for r,order:=range [][]int64{{0,1,4,5,0},{5,0,4,1,0},{0,4,1,5,0}}{
   for _,mode:=range order{
    ma1080Mode.Store(mode)
    var a,c runtime.MemStats;runtime.ReadMemStats(&a);now:=time.Now();cpu:=ma1089CPU()
    var leaves []ma1089Leaf
    raw,_,stat,e:=repPQEncode(bytes.NewReader(b),int64(len(b)),repPQOptions{Target:4096},func(class string,id repPQID,data []byte)error{
     if sha256.Sum256(data)!=id{return fmt.Errorf("bad leaf emission %x",id[:6])}
     leaves=append(leaves,ma1089Leaf{class,id});return nil
    })
    enc,encCPU:=time.Since(now).Nanoseconds(),ma1089CPU()-cpu;runtime.ReadMemStats(&c);alloc:=c.TotalAlloc-a.TotalAlloc;mustOK(t,e)
    if bytes0==nil{bytes0,leaves0,stats0=raw,leaves,stat}
    if !bytes.Equal(bytes0,raw)||!reflect.DeepEqual(leaves0,leaves)||!reflect.DeepEqual(stats0,stat){t.Fatal("stored recipe or group bytes changed",name)}
    if stat.LogicalPages==0{t.Fatal("lack of native page coverage",name)}
    src:=l.s.newRepSource(ah.Root.Descs,nil)
    open,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(ah.Root.Rep);mustOK(t,e)
    if open.Rep.Kind!=repKindParquet{t.Fatal("not a Parquet root",name)}
    h:=sha256.New();runtime.ReadMemStats(&a);now=time.Now();cpu=ma1089CPU()
    st,e:=repSCParquetRangeTo(open,h,0,int64(len(b)))
    dec,decCPU:=time.Since(now).Nanoseconds(),ma1089CPU()-cpu;runtime.ReadMemStats(&c);replayAlloc:=c.TotalAlloc-a.TotalAlloc;mustOK(t,e)
    d:=sha256.Sum256(b)
    if !bytes.Equal(d[:],h.Sum(nil)){t.Fatal("replay bytes changed")}
    if whole0==(repPQRangeStats{}){whole0=st}
    if st!=whole0{t.Fatal("native fetch stats changed")}
    src.close()
    t.Logf("file=%s r=%d m=%d enc=%d ecpu=%d ealloc=%d dec=%d dcpu=%d dalloc=%d logical=%d opaque=%d",name,r,mode,enc,encCPU,alloc,dec,decCPU,replayAlloc,stat.LogicalPages,stat.OpaqueChunks)
   }
  }
  l.close()
 }
}
