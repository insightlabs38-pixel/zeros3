package main
import("fmt";"runtime";"strings";"syscall";"testing";"time")
func ma1586CPU(t *testing.T)int64{var u syscall.Rusage;mustOK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func TestMA1587LongCursorHoldouts(t *testing.T){
 oldOn,oldNS,oldCur:=ma1586On,nsHashBlock,journalCursorBlock
 defer func(){ma1586On,nsHashBlock,journalCursorBlock=oldOn,oldNS,oldCur}()
 for _,lane:=range []struct{name string;n int; block int64;seal,willTap bool}{
  {"long-distinct",6200,16<<20,false,true},
  {"long-overwrites",6900,16<<20,false,true},
 }{
  ma1586On=false
  nsHashBlock,journalCursorBlock=lane.block,lane.block
  t.Run(lane.name,func(t *testing.T){
   dir:=t.TempDir()
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   mustOK(t,s.CreateBucket("b"))
   put:=func(i int){
    id:=i
    if lane.name=="long-overwrites"{id=i%383}
    key:=fmt.Sprintf("object-%05d/%s",id,strings.Repeat("release-file/",64))
    _,e:=s.PutObject("b",key,[]byte(fmt.Sprintf("payload-%05d",i)),"text/plain",nil);mustOK(t,e)
   }
   for i:=range lane.n{put(i)}
   if lane.name=="long-overwrites"{mustOK(t,s.nsConsolidate(true))}
   if lane.seal{df40Seal(t,s)}
   prev,e:=readJournalCursor(dir,nil);mustOK(t,e)
   for i:=lane.n;i<lane.n+28;i++{put(i)}
   want,e:=readJournalCursor(dir,&prev);mustOK(t,e)
   if prev.Offset<4<<20||want.Offset>16<<20{t.Fatal("long cursor did not fall in the expected final block",prev.Offset,want.Offset)}
   if want.Offset<=prev.Offset {t.Fatal("append didn't advance the cursor")}
   for pair:=range 5{for a:=range 2{
    arm:=(a+pair)%2
    ma1586On=arm==1
    b:=ma1586Taken
    var m0,m1 runtime.MemStats
    runtime.ReadMemStats(&m0);st,cpu:=time.Now(),ma1586CPU(t)
    for range 4{
     got,e:=readJournalCursor(dir,&prev);mustOK(t,e)
     if got!=want{t.Fatal("journal proof changed",lane.name,got,want)}
    }
    w,c:=time.Since(st).Nanoseconds(),ma1586CPU(t)-cpu
    runtime.ReadMemStats(&m1)
    used:=ma1586Taken-b
    if arm==1&&lane.willTap && used!=4||(!lane.willTap||arm==0)&&used!=0{
     t.Fatal("unexpected paired proof routing",lane.name,arm,used)
    }
    t.Logf("MA1587 exact lane=%s pair=%d arm=%d previous=%d now=%d tapped=%d cpu_ns=%d wall_ns=%d alloc=%d",lane.name,pair,arm,prev.Offset,want.Offset,used,c,w,m1.TotalAlloc-m0.TotalAlloc)
   }}
  })
 }
}
