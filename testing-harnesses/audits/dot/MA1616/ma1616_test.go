package main
import("crypto/sha256";"encoding/binary";"fmt";"os";"path/filepath";"runtime";"slices";"syscall";"testing";"time")
func ma1614CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1616BoundedMultipartPageReads(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 defer func(){ma1614Mode=0}()
 for _,n:=range []int{128,1024,8193,32768}{
  refs:=make([]chunkRef,n)
  var total int64
  for i:=range refs{
   var raw[16]byte;binary.LittleEndian.PutUint64(raw[:],uint64(i));binary.LittleEndian.PutUint64(raw[8:],uint64(n))
   length:=int64(16000+i%40017);refs[i]=chunkRef{SHA256:fmt.Sprintf("%x",sha256.Sum256(raw[:])),Length:length};total+=length
  }
  dir:=t.TempDir()
  s,e:=openStoreWithFeatures(dir,true,true,false,false,false,storeResearch{multipartPages:true});mustOK(t,e)
  ma1614Mode=3
  want,e:=s.writeJournalPartPages(refs,total);mustOK(t,e)
  p:=filepath.Join(dir,"journal",journalPartPagesDir)
  entries,e:=os.ReadDir(p);mustOK(t,e)
  var stored,allocated int64
  for _,x:=range entries{fi,e:=x.Info();mustOK(t,e);stored+=fi.Size();allocated+=allocatedBytes(filepath.Join(p,x.Name()))}
  t.Logf("MA1616 layout refs=%d files=%d stored=%d physical=%d",n,len(entries),stored,allocated)
  for pair:=range 5{for a:=range 2{
   arm:=(pair+a)%2
   ma1614Mode=3|arm<<2
   var m0,m1,m2 runtime.MemStats;runtime.ReadMemStats(&m0)
   cw,st:=ma1614CPU(t),time.Now()
   for range 5{got,e:=s.writeJournalPartPages(refs,total);mustOK(t,e);if got!=want{t.Fatal("page IDs changed",n,arm)}}
   wCPU,wWall:=ma1614CPU(t)-cw,time.Since(st).Nanoseconds();runtime.ReadMemStats(&m1)
   cr,st:=ma1614CPU(t),time.Now()
   for range 5{got,e:=s.multipartPageRefs(want,nil,total);mustOK(t,e);if !slices.Equal(got,refs){t.Fatal("journal page rows changed",n,arm)}}
   rCPU,rWall:=ma1614CPU(t)-cr,time.Since(st).Nanoseconds();runtime.ReadMemStats(&m2)
   t.Logf("MA1616 exact refs=%d pair=%d arm=%d writer_alloc=%d reader_alloc=%d writer_nalloc=%d reader_nalloc=%d writer_cpu_ns=%d reader_cpu_ns=%d writer_wall_ns=%d reader_wall_ns=%d",
     n,pair,arm,m1.TotalAlloc-m0.TotalAlloc,m2.TotalAlloc-m1.TotalAlloc,m1.Mallocs-m0.Mallocs,m2.Mallocs-m1.Mallocs,wCPU,rCPU,wWall,rWall)
  }}
  after,e:=os.ReadDir(p);mustOK(t,e)
  if len(after)!=len(entries){t.Fatal("bytes no longer deduplicate after workspace change",n)}
  mustOK(t,s.Close())
 }
}
