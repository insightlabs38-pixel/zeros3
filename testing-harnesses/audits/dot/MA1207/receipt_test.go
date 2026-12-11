package main
import("bytes";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"syscall";"sync";"sync/atomic";"testing";"time")
var ma1207Mode,ma1207FullSkips atomic.Int64
var ma1207AheadPuts,ma1207DemandPuts,ma1207SeedPuts,ma1207Skipped atomic.Int64
func ma1207FileBlocks(t *testing.T,root string)int64{
 var total int64
 e:=filepath.WalkDir(filepath.Join(root,remoteDiskCacheDir),func(path string,d fs.DirEntry,e error)error{
  if e!=nil{if os.IsNotExist(e){return nil};return e}
  if !d.IsDir(){f,e:=d.Info();if e!=nil{return e};total+=f.Sys().(*syscall.Stat_t).Blocks*512}
  return nil
 });mustOK(t,e);return total
}
func TestMA1207BoundedPrefetch(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,family:=range []string{"sqlite"}{
  for _,cap:=range []int64{2<<20,3<<20}{
   for _,scan:=range []string{"peer","prefix","interior","tail","curl-prefix","curl-interior","curl-tail"}{
    for repeat:=0;repeat<3;repeat++{for slot:=0;slot<4;slot++{
     mode:=[]int64{0,6,7,8}[(repeat+slot)%4]
     t.Run(fmt.Sprintf("%s/%d/%s/%d/%d",family,cap,scan,mode,repeat),func(t *testing.T){
      ma1207Mode.Store(mode);ma1207FullSkips.Store(0);evictBeforeScan:=int64(0)
    backend:=newDF22Remote(t)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    main,peer:="sqlite-autoconf-3550000","zlib-1.4"
    if family=="curl"{main,peer="curl-8.14.1","nginx-1.28.0"}
    bodies:=map[string][]byte{}
    for _,k:=range []string{main,peer,"curl-8.14.1"}{
     prefix:="../../lr430/inputs/";if k=="pingora-0.6.0"{prefix="../../lr442/inputs/"}else if k=="sqlite-autoconf-3550000"||k=="zlib-1.4"{prefix="../../ma1171/inputs/"};body,e:=os.ReadFile(prefix+k+".tar.gz");mustOK(t,e);bodies[k]=body
     _,e=s.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    }
    mustOK(t,s.Close())
    _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    df22Init(t,root,backend,"ma1207");remoteDiskCacheBytes=cap
    s,e=OpenStore(root);mustOK(t,e)
    o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
    r,e:=s.remoteOffload(o);mustOK(t,e)
    if r.Packs<2||r.VerifyBytes!=r.ObjectBytes{t.Fatal("invalid verified input",r)}
    restart:=func(){
      mustOK(t,s.Close());closeRemoteStore(root)
      s,e=OpenStore(root);mustOK(t,e)
    }
    restart()
    serve:=func(phase string,keys []string,positions,lengths []int){
     t.Helper()
     rs,e:=remoteStoreFor(root);mustOK(t,e)
     before:=rs.snapshot();a,d,seed,skip:=ma1207AheadPuts.Load(),ma1207DemandPuts.Load(),ma1207SeedPuts.Load(),ma1207Skipped.Load()
     h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
     read:=func(i int,key string){
      body:=bodies[key];lo,n:=positions[i],lengths[i]
      head:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+n-1)};status:=206
      if lo==0&&n==len(body){head=nil;status=200}
      res:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/"+key,nil,head)
      data,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
      if res.StatusCode!=status||!bytes.Equal(data,body[lo:lo+n]){t.Fatal("signed result changed",key,phase,i)}
     }
     if phase=="active-scan"{
       var w sync.WaitGroup; ready:=make(chan struct{})
       for i,key:=range keys{w.Add(1);go func(){defer w.Done();<-ready;read(i,key)}()}
       close(ready);w.Wait()
     }else{for i,key:=range keys{read(i,key)}}
     server.Close()
     deadline:=time.Now().Add(6*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("ahead did not quiesce")}
     after:=rs.snapshot()
     if phase=="active-scan"{evictBeforeScan=after.DiskEvictions-before.DiskEvictions
      t.Logf("concurrent cap=%d mode=%d repeat=%d full_skips=%d evictions=%d",cap,mode,repeat,ma1207FullSkips.Load(),evictBeforeScan)
     }
     t.Logf("family=%s cap=%d scan=%s phase=%s signed=%d gets=%d get_bytes=%d disk_hits=%d disk_writes=%d evictions=%d actual=%d variant=%d repeat=%d ahead_put=%d demand_put=%d seed_put=%d offered_skipped=%d",family,cap,scan,phase,len(keys),after.Gets-before.Gets,after.GetBytes-before.GetBytes,after.DiskHits-before.DiskHits,after.DiskWrites-before.DiskWrites,after.DiskEvictions-before.DiskEvictions,ma1207FileBlocks(t,root),mode,repeat,ma1207AheadPuts.Load()-a,ma1207DemandPuts.Load()-d,ma1207SeedPuts.Load()-seed,ma1207Skipped.Load()-skip)
    }
    var keys []string;var pos,lens []int
    for i:=0;i<24;i++{
     keys=append(keys,peer)
     n:=len(bodies[peer])
     lo:=n/2+(i%4)*4096
     if i%2==1{lo=(i*129079+n/3)%(n-4096)}
     pos=append(pos,lo);lens=append(lens,4096)
    }
    serve("peer-warm",keys,pos,lens)
    restart()
    scanKeys:=[]string{main,"curl-8.14.1"}
    if repeat%2==1{scanKeys[0],scanKeys[1]=scanKeys[1],scanKeys[0]}
    serve("active-scan",scanKeys,[]int{0,0},[]int{len(bodies[scanKeys[0]]),len(bodies[scanKeys[1]])})
    var comeback []string
    var offsets []int
    for i:=range keys{
     k:=peer;lo:=pos[i]
     if scan!="peer"{
       k=main
       if len(scan)>5&&scan[:5]=="curl-"{k="curl-8.14.1"}
       n:=len(bodies[k])
       lo=128+(i*18929)%(n/6)
       if scan=="tail"||scan=="curl-tail"{lo=n-4096-(i*18929)%(n/6)}
       if scan=="interior"||scan=="curl-interior"{lo=n/3+(i*18929)%(n/6)}
     }
     comeback=append(comeback,k);offsets=append(offsets,lo)
    }
    restart()
    serve("return",comeback,offsets,lens)
    restart()
    serve("repeat-return",comeback,offsets,lens)
    check,e:=s.Verify(true);mustOK(t,e);if !check.OK(){t.Fatal(check.Issues)}
    mustOK(t,s.Close());closeRemoteStore(root)
   })
   }
  }
 }
 }
}
}
