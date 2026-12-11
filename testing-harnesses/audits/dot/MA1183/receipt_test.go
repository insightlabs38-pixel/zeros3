package main
import("bytes";"encoding/json";"fmt";"io";"net/http/httptest";"os";"runtime";"sync/atomic";"syscall";"testing")
var ma1183On atomic.Bool
func ma1183CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1183OffloadPlanning(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,n:=range []int{16,512}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   backend:=newDF22Remote(t)
   root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   inputs:=map[string][]byte{}
   names:=[]string{"curl-8.14.1","nginx-1.28.0"}
   for _,name:=range names{
    body,e:=os.ReadFile("../../lr430/inputs/"+name+".tar.gz");mustOK(t,e);inputs[name]=body
    _,e=s.PutObject("b",name,body,"application/octet-stream",nil);mustOK(t,e)
   }
   s.sealSegments()
   for i:=0;i<n;i++{
    body:=genRandomBytes(int64(118300+i),(3+i%11)<<10)
    k:=fmt.Sprintf("small-%04d",i);_,e=s.PutObject("b",k,body,"application/octet-stream",nil);mustOK(t,e)
    if i%35==34{s.sealSegments()}
   }
   s.sealSegments();mustOK(t,s.Close())
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   df22Init(t,root,backend,"ma1183")
   s,e=OpenStore(root);mustOK(t,e);defer s.Close()
   opt:=DefaultRemoteOffloadOptions();opt.Apply=false;opt.BundleBelow=0
   ma1183On.Store(false)
   p,e:=s.remoteOffload(opt);mustOK(t,e)
   want,e:=json.Marshal(p);mustOK(t,e)
   if p.Packs<2{t.Fatalf("missing remote dry plan: %+v",p)}
   for pair:=0;pair<4;pair++{
    for _,on:=range []bool{pair%2==1,pair%2==0}{
      ma1183On.Store(on);runtime.GC()
      var a,b runtime.MemStats;runtime.ReadMemStats(&a);t0:=ma1183CPU()
      var got RemoteOffloadReport
      for i:=0;i<8;i++{got,e=s.remoteOffload(opt);mustOK(t,e)}
      cpu:=ma1183CPU()-t0;runtime.ReadMemStats(&b)
      check,e:=json.Marshal(got);mustOK(t,e);if !bytes.Equal(want,check){t.Fatal("plan report changed",string(want),string(check))}
      t.Logf("objects=%d pair=%d variant=%v cpu=%d alloc=%d selected=%d remote_bytes=%d",n,pair,on,cpu,b.TotalAlloc-a.TotalAlloc,p.Packs,p.ObjectBytes)
    }
   }
   ma1183On.Store(true);opt.Apply=true
   report,e:=s.remoteOffload(opt);mustOK(t,e)
   if report.Packs!=p.Packs||report.VerifyBytes!=report.ObjectBytes{t.Fatalf("applied scope changed %+v",report)}
   h,signer:=newTestServerAndSignerFor(t,s);front:=httptest.NewServer(h);defer front.Close()
   for _,name:=range names{
    body:=inputs[name]
    for _,lo:=range []int{45,len(body)/2,len(body)-4096}{
     r:=doSignedRequest(t,front.Client(),front.URL,signer,"GET","/b/"+name,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",lo,lo+4095)})
     got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
     if r.StatusCode!=206||!bytes.Equal(got,body[lo:lo+4096]){t.Fatal("signed remote replay changed",name,lo)}
    }
   }
   audit,e:=s.Verify(true);mustOK(t,e);if !audit.OK(){t.Fatal(audit.Issues)}
  })
 }
}
