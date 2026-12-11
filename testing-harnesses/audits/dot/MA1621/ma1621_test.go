package main
import("crypto/sha256";"encoding/binary";"fmt";"runtime";"slices";"syscall";"testing";"time")
func ma1621CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1621RepeatedLeafRosters(t *testing.T){
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j2")
 defer func(){ma1621Mode=false}()
 makeRef:=func(i int)chunkRef{var x[8]byte;binary.LittleEndian.PutUint64(x[:],uint64(i));return chunkRef{SHA256:fmt.Sprintf("%x",sha256.Sum256(x[:])),Length:32000}}
 const entries=2*journalPartPageRows+33
 core:=make([]chunkRef,entries);for i:=range core{core[i]=makeRef(i)}
 for _,lane:=range []string{"adjacent-root","changed-first","changed-last","all-unique"}{
  s,e:=openStoreWithFeatures(t.TempDir(),true,false,false,false,false,storeResearch{multipartPages:true});mustOK(t,e)
  var roots []string
  var want [][]chunkRef
  for row:=range 32{
   b:=slices.Clone(core)
   switch lane{
   case "changed-first":b[3]=makeRef(100000+row)
   case "changed-last":b[entries-2]=makeRef(100000+row)
   case "all-unique":
    for k:=range b{b[k]=makeRef(100000+row*entries+k)}
   }
   root,e:=s.writeJournalPartPages(b,int64(entries*32000));mustOK(t,e)
   roots=append(roots,root);want=append(want,b)
  }
  for pair:=range 5{for a:=range 2{
   arm:=(a+pair)%2;ma1621Mode=arm==1
   s.replayIn=&strIntern{}
   r0,h0:=ma1621Reads.Load(),ma1621Hits.Load()
   var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0)
   st,cpu:=time.Now(),ma1621CPU(t)
   for i,root:=range roots{
    got,e:=s.multipartPageRefs(root,nil,int64(entries*32000));mustOK(t,e)
    if !slices.Equal(got,want[i]){t.Fatal("leaf digest or ordered row changed",lane,arm,i)}
   }
   w,c:=time.Since(st).Nanoseconds(),ma1621CPU(t)-cpu;runtime.ReadMemStats(&m1)
   s.replayIn=nil
   t.Logf("MA1621 exact lane=%s pair=%d arm=%d roots=%d reads=%d hits=%d alloc=%d nalloc=%d cpu_ns=%d wall_ns=%d",lane,pair,arm,len(roots),ma1621Reads.Load()-r0,ma1621Hits.Load()-h0,m1.TotalAlloc-m0.TotalAlloc,m1.Mallocs-m0.Mallocs,c,w)
  }}
  mustOK(t,s.Close())
 }
}
