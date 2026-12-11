package main
import("bytes";"crypto/sha256";"fmt";"io";"net/http/httptest";"os";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1223Reuse atomic.Bool
func ma1223CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1223SerialRecallProof(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,count:=range []int{4,24}{for _,bundle:=range []bool{false,true}{
  t.Run(fmt.Sprintf("%d/%t",count,bundle),func(t *testing.T){
   root,bodies:=df22Store(t,count,1_200_000)
   backend:=newDF22Remote(t);df22Init(t,root,backend,"ma1223")
   s,e:=OpenStore(root);mustOK(t,e)
   digests:=map[string][32]byte{}
   for _,p:=range s.packSnap().packs{
    if p.tier!=tierCold{continue}
    b,e:=os.ReadFile(p.path);mustOK(t,e);digests[p.id]=sha256.Sum256(b)
   }
   o:=DefaultRemoteOffloadOptions();o.Apply=true;o.BundleBelow=0
   if bundle{o.BundleBelow=2<<20;o.BundleTarget=5<<20}
   off,e:=s.remoteOffload(o);mustOK(t,e)
   if off.Packs<2||off.VerifyBytes!=off.ObjectBytes||bundle&&off.Bundles==0{t.Fatal("fixture did not use exact remote path",off)}
   mustOK(t,s.Close());closeRemoteStore(root)
   var wantStats [3]int64
   for pair:=0;pair<4;pair++{for arm:=0;arm<2;arm++{
    reuse:=(pair+arm)%2!=0;ma1223Reuse.Store(reuse)
    dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(root)))
    s,e=OpenStore(dst);mustOK(t,e)
    stock,e:=s.remoteRecall(nil,false);mustOK(t,e)
    rs,e:=remoteStoreFor(dst);mustOK(t,e);before:=rs.snapshot()
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    t0,cpu0:=time.Now(),ma1223CPU()
    got,e:=s.remoteRecall(nil,true)
    cpu,wall:=ma1223CPU()-cpu0,time.Since(t0);runtime.ReadMemStats(&b);mustOK(t,e)
    if got.DryRun||got.Packs!=stock.Packs||got.Bytes!=stock.Bytes{t.Fatal("move scope changed",got,stock)}
    after:=rs.snapshot();v:=[3]int64{after.GetBytes-before.GetBytes,int64(got.Packs),got.Bytes}
    if pair==0&&arm==0{wantStats=v}else if v!=wantStats{t.Fatal("origin bytes or recall scope changed",v,wantStats)}
    mustOK(t,s.Close());closeRemoteStore(dst)
    s,e=OpenStore(dst);mustOK(t,e)
    verify,e:=s.Verify(true);mustOK(t,e);if !verify.OK(){t.Fatal(verify.Issues)}
    seen:=0
    for _,p:=range s.packSnap().packs{
     if expected,ok:=digests[p.id];ok{
      raw,e:=os.ReadFile(p.path);mustOK(t,e)
      if remoteBodyAt(p.path)!=nil||sha256.Sum256(raw)!=expected{t.Fatal("recalled pack identity changed",p.id)}
      seen++
     }
    }
    if seen!=len(digests){t.Fatal("missing exact pack",seen,len(digests))}
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    for k,body:=range bodies{
     r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+k,nil,map[string]string{"Range":"bytes=65536-69631"})
     data,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
     if r.StatusCode!=206||!bytes.Equal(data,body[65536:69632]){t.Fatal("recalled signed content changed",k)}
    }
    srv.Close();mustOK(t,s.Close());closeRemoteStore(dst);mustOK(t,os.RemoveAll(dst))
    t.Logf("input=%d bundled=%t pair=%d reuse=%t packs=%d wire=%d gets=%d cpu=%d wall=%d alloc=%d mallocs=%d signed=%d",count,bundle,pair,reuse,got.Packs,v[0],after.Gets-before.Gets,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(bodies))
   }}
  })
 }}
}
