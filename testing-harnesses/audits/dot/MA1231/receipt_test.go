package main
import("crypto/sha256";"fmt";"io";"os";"runtime";"sync";"sync/atomic";"syscall";"testing";"time")
var ma1231Mode,ma1231Rejected,ma1231Alloc,ma1231Actual,ma1231ActualPeak,ma1231ChargedPeak atomic.Int64
var ma1231Pools [3]sync.Pool
func ma1231Peak(p *atomic.Int64,n int64){for a:=p.Load();n>a;a=p.Load(){if p.CompareAndSwap(a,n){return}}}
func ma1231CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1231ShortScanWindows(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 for _,fixture:=range []struct{n,size int}{{32,768<<10},{24,1100<<10},{4,6<<20}}{
  t.Run(fmt.Sprintf("%d/%d",fixture.n,fixture.size),func(t *testing.T){
   root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   for i:=0;i<fixture.n;i++{
    body:=genRandomBytes(int64(123100+i),fixture.size)
    _,e=s.PutObject("b",fmt.Sprintf("pack-%03d",i),body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   if fixture.n==32{
    reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    _,e=s.repack(reach,repackOptions{MaxLivePercent:100,TargetBytes:256<<10,ConsolidateBelow:850<<10,ConsolidateMin:2});mustOK(t,e)
   }
   mustOK(t,s.Close())
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   be:=newDF22Remote(t);df22Init(t,root,be,"ma1231")
   s,e=OpenStore(root);mustOK(t,e)
   type sample struct{path string;sha [32]byte;size int64}
   var targets []sample
   for _,p:=range s.packSnap().packs{
    if p.tier!=tierCold{continue}
    data,e:=os.ReadFile(p.path);mustOK(t,e)
    targets=append(targets,sample{p.path,sha256.Sum256(data),int64(len(data))})
   }
   o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
   r,e:=s.remoteOffload(o);mustOK(t,e)
   eligible:=targets[:0]
   for _,p:=range targets{if remoteBodyAt(p.path)!=nil{eligible=append(eligible,p)}}
   if len(eligible)<fixture.n||r.Packs!=len(eligible)||r.VerifyBytes!=r.ObjectBytes{t.Fatal("fixture did not offload enough raw pack bodies",r.Packs,len(eligible),fixture.n)}
   if fixture.n==32{
    kept:=eligible[:0]
    for _,target:=range eligible{if target.size<=512<<10{kept=append(kept,target)}}
    if len(kept)<fixture.n{t.Fatal("small pack coverage after forced selection",len(kept),fixture.n)}
    eligible=kept
   }
   targets=eligible[:fixture.n]
   minSize,maxSize:=int64(1<<62),int64(0)
   for _,target:=range targets{minSize=min(minSize,target.size);maxSize=max(maxSize,target.size)}
   if int64(fixture.size)>remoteScanWindow&&maxSize<=remoteScanWindow{t.Fatal("wide scan window control not exercised",maxSize)}
   if fixture.n==32&&maxSize>512<<10{t.Fatal("small scan window control not exercised",maxSize)}
   t.Logf("fixture_bytes=%d packs=%d min_pack=%d max_pack=%d",fixture.size,len(targets),minSize,maxSize)
   mustOK(t,s.Close());closeRemoteStore(root)
   for pair:=0;pair<4;pair++{for arm:=0;arm<3;arm++{
    ma1231Mode.Store(int64((pair+arm)%3))
    s,e=OpenStore(root);mustOK(t,e);rs,e:=remoteStoreFor(root);mustOK(t,e)
    if remoteScanHeld.Load()!=0||ma1231Actual.Load()!=0{t.Fatal("unreleased window")}
    ma1231ActualPeak.Store(0);ma1231ChargedPeak.Store(0)
    runtime.GC();runtime.GC()
    rejected0,alloc0:=ma1231Rejected.Load(),ma1231Alloc.Load();before:=rs.snapshot()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    start,cpu0:=time.Now(),ma1231CPU()
    var wg sync.WaitGroup
    ready:=make(chan struct{},len(targets));finish:=make(chan struct{})
    for _,target:=range targets{wg.Go(func(){
     f,e:=openPackScan(target.path)
     if e!=nil{ready<-struct{}{};t.Errorf("open: %v",e);return}
     defer f.Close()
     buf:=make([]byte,32<<10)
     n,e:=f.Read(buf);ready<-struct{}{};<-finish
     if e!=nil||n==0{t.Errorf("initial scan: %v",e);return}
     h:=sha256.New();h.Write(buf[:n])
     rest,e:=io.Copy(h,f)
     if e!=nil||rest+int64(n)!=target.size||[32]byte(h.Sum(nil))!=target.sha{t.Errorf("scan bytes changed (%v)",e)}
    })}
    for range targets{<-ready}
    held,actual:=remoteScanHeld.Load(),ma1231Actual.Load()
    close(finish);wg.Wait()
    cpu,wall:=ma1231CPU()-cpu0,time.Since(start);runtime.ReadMemStats(&b)
    if remoteScanHeld.Load()!=0||ma1231Actual.Load()!=0||ma1231ActualPeak.Load()>remoteScanBudget{t.Fatal("window bound or release changed")}
    after:=rs.snapshot()
    t.Logf("fixture=%d packs=%d pair=%d mode=%d held=%d actual=%d actual_peak=%d charged_peak=%d budget_misses=%d window_alloc=%d heap_alloc=%d cpu=%d wall=%d bytes=%d gets=%d",fixture.size,len(targets),pair,ma1231Mode.Load(),held,actual,ma1231ActualPeak.Load(),ma1231ChargedPeak.Load(),ma1231Rejected.Load()-rejected0,ma1231Alloc.Load()-alloc0,b.TotalAlloc-a.TotalAlloc,cpu,wall,after.GetBytes-before.GetBytes,after.Gets-before.Gets)
    mustOK(t,s.Close());closeRemoteStore(root)
   }}
  })
 }
}
