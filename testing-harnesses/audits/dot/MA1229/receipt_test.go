package main
import("archive/tar";"bytes";"compress/gzip";"fmt";"io";"net/http/httptest";"os";"runtime";"strings";"sync/atomic";"syscall";"testing";"time")
var ma1229Borrow atomic.Bool
var ma1229Loans,ma1229Mismatch atomic.Int64
func ma1229CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1229SignedRemoteFDs(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 f,e:=os.Open("../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz");mustOK(t,e)
 z,e:=gzip.NewReader(f);mustOK(t,e);tr:=tar.NewReader(z)
 var source []byte
 for{
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if strings.HasSuffix(h.Name,"/sqlite3.c"){
   source,e=io.ReadAll(io.LimitReader(tr,5<<20));mustOK(t,e);break
  }
 }
 mustOK(t,z.Close());mustOK(t,f.Close())
 if len(source)<4<<20{t.Fatal("holdout source member not found")}
 for _,lane:=range []string{"raw","blocked","native"}{t.Run(lane,func(t *testing.T){
  bodies:=map[string][]byte{"constructed":b5Text(122101,5<<20),"release":source}
  var root string
  if lane=="native"{root=df23Native(t,bodies)}else{
   root=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);b5PutAll(t,s,bodies);mustOK(t,s.Close())
   if lane=="blocked"{b5Repack(t,root,repackOptions{BlockLog:14,TargetBytes:4<<20})}
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
  }
  be:=newDF22Remote(t);s:=df23Offload(t,root,be,"");mustOK(t,s.Close());closeRemoteStore(root)
  for _,fdCap:=range []string{"0","64"}{t.Setenv("ZEROS3_PACK_FDS",fdCap);n:=4096;for pair:=0;pair<6;pair++{for a:=0;a<2;a++{
   project:=(pair+a)%2!=0;ma1229Borrow.Store(project)
   s,e:=OpenStore(root);mustOK(t,e);rs,e:=remoteStoreFor(root);mustOK(t,e);before:=rs.snapshot()
   h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
   c:=&remoteReadIndexes;c.Lock();clear(c.m);c.order=nil;c.used=0;c.Unlock()
   var x,y runtime.MemStats;runtime.GC();runtime.ReadMemStats(&x)
   start,cpu0,opens0,loans0,mismatch0:=time.Now(),ma1229CPU(),packOpens.Load(),ma1229Loans.Load(),ma1229Mismatch.Load()
   for i:=0;i<48;i++{
    k:=[]string{"constructed","release"}[i%2];body:=bodies[k]
    lo:=128+(i*468331)%(len(body)-n-128)
    header:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+n-1)}
    r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+k,nil,header)
    got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
    if r.StatusCode!=206||!bytes.Equal(got,body[lo:lo+n]){t.Fatal("signed range changed",lane,i,n)}
   }
   deadline:=time.Now().Add(6*time.Second)
   for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
   if rs.ahead.Load()!=0{t.Fatal("unsettled")}
   cpu,wall:=ma1229CPU()-cpu0,time.Since(start);runtime.ReadMemStats(&y)
   after:=rs.snapshot()
   t.Logf("lane=%s fd_cap=%s pair=%d borrow=%t opens=%d loans=%d mismatch=%d cpu=%d wall=%d alloc=%d mallocs=%d wire=%d gets=%d",lane,fdCap,pair,project,packOpens.Load()-opens0,ma1229Loans.Load()-loans0,ma1229Mismatch.Load()-mismatch0,cpu,wall,y.TotalAlloc-x.TotalAlloc,y.Mallocs-x.Mallocs,after.GetBytes-before.GetBytes,after.Gets-before.Gets)
   srv.Close();mustOK(t,s.Close());closeRemoteStore(root)
  }}}
  ma1229Borrow.Store(true)
  s,e:=OpenStore(root);mustOK(t,e)
  rep,e:=s.remoteRecall(nil,true);mustOK(t,e);if rep.Packs==0{t.Fatal("recall control not exercised")}
  mustOK(t,s.Close());closeRemoteStore(root)
  s,e=OpenStore(root);mustOK(t,e)
  df22ReadAll(t,s,bodies)
  mustOK(t,s.Close());closeRemoteStore(root)
 });}
}
