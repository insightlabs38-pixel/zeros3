package main
import("bytes";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"syscall";"sync/atomic";"testing";"time")
var ma1192On atomic.Bool
var ma1192AheadPuts,ma1192DemandPuts,ma1192SeedPuts,ma1192Skipped atomic.Int64
func ma1192FileBlocks(t *testing.T,root string)int64{
 var total int64
 e:=filepath.WalkDir(filepath.Join(root,remoteDiskCacheDir),func(path string,d fs.DirEntry,e error)error{
  if e!=nil{if os.IsNotExist(e){return nil};return e}
  if !d.IsDir(){f,e:=d.Info();if e!=nil{return e};total+=f.Sys().(*syscall.Stat_t).Blocks*512}
  return nil
 });mustOK(t,e);return total
}
func TestMA1192PeerOrRevisit(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,cap:=range []int64{2<<20,3<<20}{
  for _,scan:=range []string{"peer","prefix","tail"}{
   for _,on:=range []bool{false,true}{
   t.Run(fmt.Sprintf("%d/%s/%v",cap,scan,on),func(t *testing.T){
    ma1192On.Store(on)
    backend:=newDF22Remote(t)
    root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    const main="pingora-0.6.0";const peer="zlib-1.4"
    bodies:=map[string][]byte{}
    for _,k:=range []string{main,peer}{
     prefix:="../../lr442/inputs/";if k==peer{prefix="../../ma1171/inputs/"};body,e:=os.ReadFile(prefix+k+".tar.gz");mustOK(t,e);bodies[k]=body
     _,e=s.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
    }
    mustOK(t,s.Close())
    _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
    df22Init(t,root,backend,"ma1192");remoteDiskCacheBytes=cap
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
     before:=rs.snapshot();a,d,seed,skip:=ma1192AheadPuts.Load(),ma1192DemandPuts.Load(),ma1192SeedPuts.Load(),ma1192Skipped.Load()
     h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
     for i,key:=range keys{
      body:=bodies[key];lo,n:=positions[i],lengths[i]
      head:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+n-1)};status:=206
      if lo==0&&n==len(body){head=nil;status=200}
      res:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/"+key,nil,head)
      data,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
      if res.StatusCode!=status||!bytes.Equal(data,body[lo:lo+n]){t.Fatal("signed result changed",key,phase,i)}
     }
     server.Close()
     deadline:=time.Now().Add(6*time.Second)
     for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
     if rs.ahead.Load()!=0{t.Fatal("ahead did not quiesce")}
     after:=rs.snapshot()
     t.Logf("cap=%d scan=%s phase=%s signed=%d gets=%d get_bytes=%d disk_hits=%d disk_writes=%d evictions=%d actual=%d variant=%v ahead_put=%d demand_put=%d seed_put=%d offered_skipped=%d",cap,scan,phase,len(keys),after.Gets-before.Gets,after.GetBytes-before.GetBytes,after.DiskHits-before.DiskHits,after.DiskWrites-before.DiskWrites,after.DiskEvictions-before.DiskEvictions,ma1192FileBlocks(t,root),on,ma1192AheadPuts.Load()-a,ma1192DemandPuts.Load()-d,ma1192SeedPuts.Load()-seed,ma1192Skipped.Load()-skip)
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
    serve("active-scan",[]string{main},[]int{0},[]int{len(bodies[main])})
    var comeback []string
    var offsets []int
    for i:=range keys{
     k:=peer;lo:=pos[i]
     if scan!="peer"{
       k=main;n:=len(bodies[k])
       lo=128+(i*18929)%(n/6)
       if scan=="tail"{lo=n-4096-(i*18929)%(n/6)}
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
