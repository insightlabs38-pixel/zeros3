package main
import(
  "bytes"
  "fmt"
  "io"
  "runtime"
  "slices"
  "syscall"
  "testing"
  "time"
)
func ma1583CPU(t *testing.T)int64{
 var u syscall.Rusage
 mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u))
 return u.Utime.Nano()+u.Stime.Nano()
}
type ma1583Reads struct {r io.ReaderAt;n,c int64}
func (f *ma1583Reads)ReadAt(p []byte,off int64)(int,error){
 n,e:=f.r.ReadAt(p,off);f.n+=int64(n);f.c++;return n,e
}
func TestMA1583JournalPrefixAllReuse(t *testing.T){
  b:=bytes.Repeat([]byte("ZeroS3 staged verification receipt "),1<<18)
  const bs=1<<20
  for _,v:=range []struct{n,p int64;name string}{
   {3*bs,3*bs,"whole-reuse"},
   {3*bs+683,3*bs,"tiny-tail"},
   {1<<13,0,"small-prefix"},
   {7*bs+326,3*bs,"multi-worker"},
  }{
   p,e:=ma1583Original(bytes.NewReader(b),v.p,bs,nil,0);mustOK(t,e)
   gold,e:=ma1583Original(bytes.NewReader(b),v.n,bs,p,v.p);mustOK(t,e)
   for pair:=range 4 {for a:=range 2{
    f:=&ma1583Reads{r:bytes.NewReader(b)}
    mode:=(a+pair)%2
    fn:=ma1583Original;if mode==1{fn=ma1583Lean}
    var m0,m1 runtime.MemStats
    runtime.ReadMemStats(&m0);c:=ma1583CPU(t);st:=time.Now()
    for range 8{
     // The instrumented reader is only for small serial paths; the large
     // independent blocks are compared with a plain concurrency-safe reader.
     var rd io.ReaderAt=f
     if v.name=="multi-worker"{rd=bytes.NewReader(b)}
     g,e:=fn(rd,v.n,bs,p,v.p);mustOK(t,e)
     if !slices.Equal(g,gold){t.Fatal("different prefix hash",v.name,mode)}
    }
    wall,cpu:=time.Since(st).Nanoseconds(),ma1583CPU(t)-c
    runtime.ReadMemStats(&m1)
    t.Logf("MA1583 hash exact pair=%d arm=%d lane=%s reads=%d bytes=%d cpu_ns=%d wall_ns=%d alloc=%d",pair,mode,v.name,f.c,f.n,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
   }}
  }
}
func TestMA1583JournalCursorValidHistory(t *testing.T){
 oldMode,oldNS,oldCur:=ma1583Fast,nsHashBlock,journalCursorBlock
 defer func(){ma1583Fast,nsHashBlock,journalCursorBlock=oldMode,oldNS,oldCur}()
 for _,cfg:=range []struct{name string;block int64;seal bool}{{"fresh",16<<20,false},{"checkpoint",4096,false},{"sealed",4096,true}}{
  nsHashBlock,journalCursorBlock=cfg.block,cfg.block
  t.Run(cfg.name,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
   defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   put:=func(i int){
     _,e=s.PutObject("b",fmt.Sprintf("key-%02d",i%41),[]byte(fmt.Sprintf("version-%05d",i)),"text/plain",nil)
     mustOK(t,e)
   }
   for i:=range 96{put(i)}
   prev,e:=readJournalCursor(dir,nil);mustOK(t,e)
   for i:=96;i<134;i++{put(i)}
   if cfg.name!="fresh"{mustOK(t,s.nsConsolidate(true))}
   if cfg.seal{df40Seal(t,s)}
   for i:=134;i<158;i++{put(i)}
   ma1583Fast=false
   want,e:=readJournalCursor(dir,&prev);mustOK(t,e)
   for pair:=range 3{for a:=range 2{
    mode:=(a+pair)%2
    ma1583Fast=mode==1
    var m0,m1 runtime.MemStats
    runtime.ReadMemStats(&m0);c:=ma1583CPU(t);st:=time.Now()
    for range 5{
     got,e:=readJournalCursor(dir,&prev);mustOK(t,e)
     if got!=want{t.Fatal("different lineage",got,want)}
    }
    wall,cpu:=time.Since(st).Nanoseconds(),ma1583CPU(t)-c;runtime.ReadMemStats(&m1)
    t.Logf("MA1583 cursor exact pair=%d arm=%d lane=%s offset=%d sequence=%d cpu_ns=%d wall_ns=%d alloc=%d",pair,mode,cfg.name,want.Offset,want.Sequence,cpu,wall,m1.TotalAlloc-m0.TotalAlloc)
   }}
  })
 }
}
