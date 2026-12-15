package main
import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "testing"
 "time"
)
func TestMA3429OwnerRedoPreflightPrice(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 defer ma3429RedoMode.Store(0);defer ma3429Count.Reads.Store(false)
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 n,rounds,reps:=4096,6,4
 if os.Getenv("MA3429_RACE")=="1"{n,rounds,reps=512,3,2}
 for _,gap:=range []int{0,23,1}{
 t.Run(fmt.Sprint(gap),func(t *testing.T){
   d:=t.TempDir();s,e:=OpenStore(d);mustOK(t,e)
   mustOK(t,s.CreateBucket("b"))
   for i:=0;i<n;i++{
    id:=fmt.Sprintf("%05d",i)
    _,e:=s.PutObject("b","keep/"+id,[]byte("payload "+id),"text/plain",nil);mustOK(t,e)
    if gap>0&&i%gap==0{
       u,e:=s.CreateMultipartUpload("b","tmp/"+id,"text/plain",nil);mustOK(t,e)
       mustOK(t,s.AbortMultipartUpload("b","tmp/"+id,u))
    }
   }
   format:=s.formatSnapshot();want:=nsDump(t,s);mustOK(t,s.Close())
   units,e:=txnUnitsOf(d,format,false,nil);mustOK(t,e)
   if len(units)!=n{t.Fatalf("need exactly one retained unit per object: %d != %d",len(units),n)}
   gaps:=0
   for i:=1;i<len(units);i++{if units[i].off!=units[i-1].end(){gaps++}}
   expected:=0;if gap>0{expected=(n-2)/gap+1}
   if gaps!=expected{t.Fatalf("interleave geometry differs: got %d want %d",gaps,expected)}
   p:=filepath.Join(d,"journal","visibility.log");before,e:=os.ReadFile(p);mustOK(t,e)
   for round:=0;round<rounds;round++{
    for phase:=0;phase<3;phase++{
     mode:=(round+phase)%3;ma3429RedoMode.Store(int32(mode))
     ma3429Count.N.Store(0);ma3429Count.B.Store(0);ma3429Count.Reads.Store(true)
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a);start:=time.Now()
     for j:=0;j<reps;j++{
       n,e:=txnRedo(d,format,nil);mustOK(t,e)
       if n!=0{t.Fatal("intact journal was redone")}
     }
     ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&b);ma3429Count.Reads.Store(false)
     var needed int64;for _,u:=range units{needed+=int64(len(u.frames))}
     if ma3429Count.B.Load()!=needed*int64(reps){t.Fatal("changed compared-byte read volume on healthy journal")}
     if (mode<2||gap==1)&&ma3429Count.N.Load()!=int64(n*reps){t.Fatal("direct read count differs")}
     if mode==2&&gap!=1&&ma3429Count.N.Load()>=int64(n*reps){t.Fatal("contiguous journal failed to coalesce")}
     t.Logf("MA3429 price gap=%d units=%d round=%d mode=%d reps=%d ns=%d bytes=%d allocs=%d reads=%d readB=%d",gap,len(units),round,mode,reps,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ma3429Count.N.Load(),ma3429Count.B.Load())
    }
   }
   if gap==0 && units[len(units)-1].end()-units[0].off>=32<<10{
      ma3429RedoMode.Store(2);ma3429Count.Faults.Store(0)
      ma3429FailWide.Store(true)
      n,e:=txnRedo(d,format,nil)
      ma3429FailWide.Store(false)
      mustOK(t,e)
      if n!=0||ma3429Count.Faults.Load()!=1{t.Fatal("must abandon prefetch after one wide read failure")}
   }
   after,e:=os.ReadFile(p);mustOK(t,e)
   if !bytes.Equal(before,after){t.Fatal("preflight changed journal")}
   ma3429RedoMode.Store(2)
   o,e:=OpenStore(d);mustOK(t,e);defer o.Close()
   if got:=nsDump(t,o);got!=want||o.txnRedone!=0{t.Fatal("owner exact state or intact redo control differs")}
  })
 }
 t.Log("MA3429 exact: intact native journals and same owner state")
}
func TestMA3429OwnerRedoControls(t *testing.T){
 ma3429RedoMode.Store(2);defer ma3429RedoMode.Store(0)
 t.Run("lost-or-torn",TestDF56RedoLostJournal)
 t.Run("gap-refused",TestDF56RedoRefusesGap)
 t.Log("MA3429 exact: real loss, tear, hole, zero, idempotence and gap refusal")
}
