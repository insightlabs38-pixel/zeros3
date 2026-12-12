package main
import(
 "bytes"
 "fmt"
 "net/http"
 "net/http/httptest"
 "os"
 "syscall"
 "testing"
 "time"
)
func lr568Footprint(t *testing.T,s *Store)(size,physical int64,packs int){
 for _,p:=range s.packSnap().packs{
  if p.open{continue}
  f,e:=os.Stat(p.path);mustOK(t,e)
  _,_,e=verifyPackFile(p.path);mustOK(t,e)
  size+=p.size;physical+=f.Sys().(*syscall.Stat_t).Blocks*512;packs++
 }
 return
}
func TestLR568ArchiveRetainedHistoryReadGrain(t *testing.T){
 g1CDCSpecific(t,"layout")
 df56Writer(t,false)
 t.Setenv("ZEROS3_JOURNAL_FORMAT","j1")
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 oldSeg:=smallObjectSegments
 smallObjectSegments=false
 defer func(){smallObjectSegments=oldSeg;lr568Fixed=0}()
 var zip [3][]byte
 for i:=range zip{b,e:=os.ReadFile(fmt.Sprintf("../tmp/rev%d.zip",i));mustOK(t,e);zip[i]=b}
 for _,width:=range []int{0,8<<10,16<<10,32<<10}{
  for _,keep:=range []int{0,1}{
   t.Run(fmt.Sprintf("%d/keep%d",width,keep),func(t *testing.T){
    dir:=t.TempDir()
    s,e:=OpenStore(dir);mustOK(t,e)
    mustOK(t,s.CreateBucket("b"))
    var initialWritten int64
    seen:=map[string]bool{}
    lr568Fixed=width
    for _,b:=range zip{
     _,e=s.PutObject("b","release.zip",b,"application/zip",nil);mustOK(t,e)
     rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
     if !rr.OK(){t.Fatal("native archive not verified")}
     _,e=s.compactLive(rr.liveSet(),compactOptions{Tier:tierHot,TargetBytes:1<<20,MinBytes:1,PackSmall:true});mustOK(t,e)
     for _,p:=range s.packSnap().packs{
      if p.open||seen[p.path]{continue}
      seen[p.path]=true;initialWritten+=p.size
     }
     if initialWritten==0{t.Fatal("no native packs from direct ingest or explicit compaction")}
    }
    lr568Fixed=0
    before,physBefore,_:=lr568Footprint(t,s)
    p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&keep});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&p))
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    if !rr.OK()||rr.HistoricalRootCount!=keep{t.Fatalf("wrong survivors %d",rr.HistoricalRootCount)}
    rep,e:=s.repack(rr,repackOptions{TargetBytes:1<<20,MaxLivePercent:100,Compress:true,RawMinBenefit:archiveMinBenefit});mustOK(t,e)
    mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
    after,phys,packs:=lr568Footprint(t,s)
    h,signer:=newTestServerAndSignerFor(t,s)
    for _,n:=range []int64{4096,64<<10,512<<10}{
     var calls,stored int64
     for i:=range 18{
      off:=(int64(i)*12243+1177)*(int64(len(zip[2]))-n)/221330
      s.purgeReadCaches()
      q:=httptest.NewRequest(http.MethodGet,"/b/release.zip",nil)
      q.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",off,off+n-1))
      signTestRequest(t,q,signer,"/b/release.zip","",nil,time.Now(),nil)
      w:=httptest.NewRecorder()
      a,b:=lr564PackCalls.Load(),lr564PackBytes.Load()
      h.ServeHTTP(w,q)
      calls+=lr564PackCalls.Load()-a;stored+=lr564PackBytes.Load()-b
      if w.Code!=206||!bytes.Equal(w.Body.Bytes(),zip[2][off:off+n]){t.Fatalf("exact archive range changed, status %d",w.Code)}
     }
     if calls==0||stored==0{t.Fatal("archive was not read from pack")}
     t.Logf("LR568 row width=%d keep=%d size=%d before=%d phys_before=%d after=%d phys=%d packs=%d ingest_pack_writes=%d maintenance_writes=%d calls=%d bytes=%d signed=18",width,keep,n,before,physBefore,after,phys,packs,initialWritten,rep.BytesWritten,calls,stored)
    }
   })
  }
 }
}
