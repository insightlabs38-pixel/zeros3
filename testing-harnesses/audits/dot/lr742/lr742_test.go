package main
import("bytes";"encoding/json";"fmt";"os";"path/filepath";"testing";"time")
func TestLR742JointProofBudget(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","2")
 oldSmall,oldPack,oldDisk,oldAhead:=smallObjectSegments,directPackTarget,remoteDiskCacheBytes,remoteReadahead
 oldPage,oldDecoded:=remoteCacheBytes,verifyWholeReuseBudget
 smallObjectSegments=false;directPackTarget=2<<20;remoteDiskCacheBytes=0;remoteReadahead=true
 defer func(){smallObjectSegments=oldSmall;directPackTarget=oldPack;remoteDiskCacheBytes=oldDisk;remoteReadahead=oldAhead;remoteCacheBytes=oldPage;verifyWholeReuseBudget=oldDecoded;ma2467Mark=nil}()
 const count=4
 for _,lane:=range []string{"prefix","piecewise"}{t.Run(lane,func(t *testing.T){
  dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
  mustOK(t,s.CreateBucket("b"))
  roots:=count
  for i:=range count{
   d,e:=os.ReadFile(filepath.Join(os.Getenv("LR740_ROOT"),fmt.Sprintf("%s-%d.bin",lane,i)));mustOK(t,e)
   _,e=s.PutObject("b",fmt.Sprintf("obj-%d",i),d,"application/octet-stream",nil);mustOK(t,e)
  }
  s.sealSegments();mustOK(t,s.Close())
  moved,e:=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  if moved.PacksMoved<4{t.Fatal("not enough physical packs")}
  backend:=newDF22Remote(t)
  s=df23Offload(t,dir,backend,"");defer s.Close()
  var reference []byte
  profiles:=[][2]int64{{8,8},{8,8},{4,12},{12,4},{15,1}}
  for rep:=range 3{ for j:=range profiles{
   arm:=(rep+j)%len(profiles)
   p:=profiles[arm]
   closeRemoteStore(dir)
   remoteCacheBytes=p[0]<<20;verifyWholeReuseBudget=p[1]<<20
   r,e:=remoteStoreFor(dir);mustOK(t,e)
   var phase [5][3]int64
   ma2467Mark=func(i int){phase[i]=[3]int64{r.stats.Gets.Load(),r.stats.GetBytes.Load(),r.stats.Evictions.Load()}}
   start:=time.Now();a,b:=lr741Fresh.Load(),lr741Uses.Load()
   before:=r.snapshot()
   result,e:=s.Verify(true);ma2467Mark=nil;mustOK(t,e)
   end:=time.Now().Add(4*time.Second)
   for r.ahead.Load()!=0&&time.Now().Before(end){time.Sleep(time.Millisecond)}
   if r.ahead.Load()!=0{t.Fatal("outstanding prefetch")}
   after:=remoteStatsDelta(r.snapshot(),before);ns:=time.Since(start).Nanoseconds()
   if !result.OK()||result.CurrentRootCount!=roots{t.Fatalf("bad Verify report: %+v",result)}
   got,e:=json.Marshal(result);mustOK(t,e)
   if reference==nil{reference=got}
   if !bytes.Equal(reference,got){t.Fatal("changed proof report",lane,rep,arm)}
   fresh,uses:=lr741Fresh.Load()-a,lr741Uses.Load()-b
   if fresh==0||uses<fresh{t.Fatal("missing schedule receipt")}
   t.Logf("LR742 row lane=%s rep=%d arm=%d pages=%d decoded=%d fresh=%d uses=%d gets=%d bytes=%d ns=%d phases=%v",
    lane,rep,arm,p[0],p[1],fresh,uses,after.Gets,after.GetBytes,ns,phase)
  }}
 })}
}
