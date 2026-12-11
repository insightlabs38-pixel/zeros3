package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "fmt"
 "io"
 "net/http"
 "net/http/httptest"
 "os"
 "runtime"
 "slices"
 "sort"
 "sync"
 "sync/atomic"
 "testing"
 "time"
)

type ma1238Delayer struct{ base http.RoundTripper; d time.Duration; started chan struct{}; once sync.Once; gets atomic.Int64}
func (del *ma1238Delayer) RoundTrip(r *http.Request)(*http.Response,error){
 if r.Method==http.MethodGet&&r.Header.Get("Range")!="" {
  del.gets.Add(1);del.once.Do(func(){close(del.started)})
  if del.d>0 {
   timer:=time.NewTimer(del.d);defer timer.Stop()
   select{case <-timer.C:case <-r.Context().Done():return nil,r.Context().Err()}
  }
 }
 return del.base.RoundTrip(r)
}
type ma1238Pack struct{path string;size int64;sha [32]byte}
func TestMA1238MixedScanPeer(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 root:=t.TempDir()
 s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
 add:=func(k string,body []byte){_,e=s.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()}
 for i:=range 22{add(fmt.Sprintf("short-%d",i),genRandomBytes(int64(123810+i),768<<10))}
 reach,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 _,e=s.repack(reach,repackOptions{MaxLivePercent:100,TargetBytes:256<<10,ConsolidateBelow:850<<10,ConsolidateMin:2});mustOK(t,e)
 for i:=range 10{add(fmt.Sprintf("medium-%d",i),genRandomBytes(int64(123850+i),1200<<10))}
 for i:=range 3{add(fmt.Sprintf("wide-%d",i),genRandomBytes(int64(123870+i),5<<20))}
 release,e:=os.ReadFile("../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz");mustOK(t,e)
 add("foreground",release)
 mustOK(t,s.Close());_,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
 origin:=newDF22Remote(t);df22Init(t,root,origin,"ma1238")
 s,e=OpenStore(root);mustOK(t,e)
 var all []ma1238Pack
 for _,p:=range s.packSnap().packs{
  if p.tier!=tierCold{continue}
  f,e:=os.Open(p.path);mustOK(t,e);sum:=sha256.New();size,e:=io.Copy(sum,f);mustOK(t,e);mustOK(t,f.Close())
  all=append(all,ma1238Pack{p.path,size,[32]byte(sum.Sum(nil))})
 }
 opt:=DefaultRemoteOffloadOptions();opt.Apply=true;opt.BundleBelow=0
 report,e:=s.remoteOffload(opt);mustOK(t,e)
 if report.VerifyBytes!=report.ObjectBytes{t.Fatal("offload proof incomplete")}
 var short,medium,wide []ma1238Pack
 for _,p:=range all{
  if remoteBodyAt(p.path)==nil{continue}
  if p.size<=512<<10{short=append(short,p)}else if p.size<2<<20{medium=append(medium,p)}else if p.size>4<<20{wide=append(wide,p)}
 }
 if len(short)<22||len(medium)<10||len(wide)<3{t.Fatal("physical controls unavailable",len(short),len(medium),len(wide))}
 targets:=append(slices.Clone(short[:22]),medium[:10]...)
 targets=append(targets,wide[:3]...)
 mustOK(t,s.Close());closeRemoteStore(root)
 for _,delay:=range []time.Duration{0,3*time.Millisecond}{
  t.Run(fmt.Sprint(delay),func(t *testing.T){
   for pair:=range 3 {for j:=range 3{
    mode:=(pair+j)%3;ma1231Mode.Store(int64(mode))
    s,e=OpenStore(root);mustOK(t,e)
    rs,e:=remoteStoreFor(root);mustOK(t,e)
    base:=rs.http.Transport;if base==nil{base=http.DefaultTransport}
    track:=&ma1238Delayer{base:base,d:delay,started:make(chan struct{})}
    original:=rs.http;copyClient:=*rs.http;copyClient.Transport=track;rs.http=&copyClient
    h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
    ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second)
    reqs:=make([]*http.Request,32);want:=make([][]byte,len(reqs));lat:=make([]int64,len(reqs))
    for i:=range reqs{
     lo:=1024+(79189*i)%(len(release)-4096-1024)
     r:=mustSignedRequest(t,signer,http.MethodGet,server.URL+"/b/foreground",nil).WithContext(ctx)
     r.Header.Set("Range",fmt.Sprintf("bytes=%d-%d",lo,lo+4095))
     reqs[i],want[i]=r,release[lo:lo+4096]
    }
    runtime.GC();ma1231ActualPeak.Store(0);ma1231ChargedPeak.Store(0)
    before:=rs.snapshot();start:=time.Now()
    var scans,peers sync.WaitGroup
    for _,p:=range targets{scans.Go(func(){
     f,e:=openPackScan(p.path);if e!=nil{t.Error(e);return};defer f.Close()
     sum:=sha256.New();n,e:=io.Copy(sum,f)
     if e!=nil||n!=p.size||[32]byte(sum.Sum(nil))!=p.sha{t.Errorf("scan mismatch %d/%d: %v",n,p.size,e)}
    })}
    select{case <-track.started:case <-ctx.Done():t.Error("no scan dispatch")}
    for w:=range 4{peers.Go(func(){
     for i:=w;i<len(reqs);i+=4{
      t0:=time.Now()
      rsp,e:=server.Client().Do(reqs[i]);if e!=nil{t.Error(e);return}
      got,e:=io.ReadAll(rsp.Body);rsp.Body.Close();lat[i]=time.Since(t0).Nanoseconds()
      if e!=nil||rsp.StatusCode!=206||!bytes.Equal(got,want[i]){t.Errorf("exact peer range mismatch %d %v",i,e);return}
     }
    })}
    scans.Wait();scan:=time.Since(start);peers.Wait()
    deadline:=time.Now().Add(5*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0||remoteScanHeld.Load()!=0||ma1231Actual.Load()!=0{t.Fatal("scan or prefetch unsettled")}
    done:=rs.snapshot();last:=time.Since(start)
    sort.Slice(lat,func(i,j int)bool{return lat[i]<lat[j]})
    if lat[0]==0||track.gets.Load()==0{t.Fatal("missing control")}
    t.Logf("delay=%d pair=%d mode=%d peers=%d peak=%d charged=%d get=%d bytes=%d peer_p50=%d peer_p95=%d peer_max=%d scan_end=%d settled=%d",
      delay.Nanoseconds(),pair,mode,len(reqs),ma1231ActualPeak.Load(),ma1231ChargedPeak.Load(),done.Gets-before.Gets,done.GetBytes-before.GetBytes,lat[15],lat[30],lat[31],scan.Nanoseconds(),last.Nanoseconds())
    cancel();server.Close();rs.http=original;mustOK(t,s.Close());closeRemoteStore(root)
   }}
  })
 }
}
