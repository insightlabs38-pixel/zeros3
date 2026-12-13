package main
import("bytes";"context";"encoding/json";"fmt";"runtime";"testing";"time")
func TestMA2479WarmAndColdPrefetch(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall,oldPack,oldDisk,oldAhead:=smallObjectSegments,directPackTarget,remoteDiskCacheBytes,remoteReadahead
 smallObjectSegments=false;directPackTarget=256<<10;remoteDiskCacheBytes=0;remoteReadahead=true
 defer func(){smallObjectSegments=oldSmall;directPackTarget=oldPack;remoteDiskCacheBytes=oldDisk;remoteReadahead=oldAhead;ma2479Inline=false}()
 dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 for j:=range 4{_,e=s.PutObject("b",fmt.Sprintf("obj-%d",j),b4Body(247900+j,1<<20),"application/octet-stream",nil);mustOK(t,e)}
 s.sealSegments();mustOK(t,s.Close())
 moved,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 if moved.PacksMoved<4{t.Fatal("insufficient real packs")}
 remote:=newDF22Remote(t);s=df23Offload(t,dir,remote,"");defer s.Close()
 var b *remoteBody
 for _,p:=range s.packSnap().packs{
  x:=remoteBodyAt(p.path)
  if x!=nil&&x.side.ObjectSize>=remotePageBytes*4 {b=x;break}
 }
 if b==nil{t.Fatal("missing remote test body")}
 rng:=[1][2]int64{{0,remotePageBytes*4}}
 var rawWant,verifyWant []byte
 for rep:=range 4{for j:=range 3{
  mode:=(rep+j)%3;ma2479Inline=mode==2
  closeRemoteStore(dir);r,e:=remoteStoreFor(dir);mustOK(t,e);r.noteObject(b.side)
  before:=r.snapshot()
  r.prefetch(b.side.Key,b.side.ObjectSize,rng[:]);r.fills.settle()
  cold:=remoteStatsDelta(r.snapshot(),before)
  if cold.Gets!=1||cold.GetBytes!=remotePageBytes*4||r.ahead.Load()!=0{t.Fatalf("cold requests not settled: %+v",cold)}
  raw:=make([]byte,remotePageBytes*4);mustOK(t,r.readAtCtx(context.Background(),b.side.Key,b.side.ObjectSize,raw,0,true))
  if rawWant==nil{rawWant=raw}else if !bytes.Equal(rawWant,raw){t.Fatal("page differs")}
  runtime.GC()
  var a,z runtime.MemStats;runtime.ReadMemStats(&a)
  hits:=r.snapshot();skipped:=ma2479Skipped.Load();start:=time.Now()
  const batches,batch=64,64
  for range batches{
   for range batch{r.prefetch(b.side.Key,b.side.ObjectSize,rng[:])}
   r.fills.settle()
  }
  ns:=time.Since(start).Nanoseconds();runtime.ReadMemStats(&z)
  warm:=remoteStatsDelta(r.snapshot(),hits)
  n:=ma2479Skipped.Load()-skipped
  want:=uint64(0);if mode==2{want=batches*batch}
  if n!=want||r.ahead.Load()!=0||warm.Gets!=0||warm.PageHits!=batches*batch*4{t.Fatalf("warm plan differs: skipped=%d %+v",n,warm)}
  t.Logf("MA2479 method rep=%d mode=%d ns=%d bytes=%d allocs=%d inline=%d",rep,mode,ns,z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs,n)
  closeRemoteStore(dir);r,e=remoteStoreFor(dir);mustOK(t,e)
  d0:=r.snapshot();start=time.Now();res,e:=s.Verify(true);mustOK(t,e);ns=time.Since(start).Nanoseconds()
  if !res.OK()||res.CurrentRootCount!=4||r.ahead.Load()!=0{t.Fatal("deep proof did not verify and settle")}
  got,e:=json.Marshal(res);mustOK(t,e)
  if verifyWant==nil{verifyWant=got}else if !bytes.Equal(verifyWant,got){t.Fatal("Verify report changed")}
  d1:=remoteStatsDelta(r.snapshot(),d0)
  t.Logf("MA2479 full rep=%d mode=%d ns=%d gets=%d bytes=%d",rep,mode,ns,d1.Gets,d1.GetBytes)
 }}
}
