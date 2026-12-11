package main
import("bytes";"fmt";"io";"net/http/httptest";"os";"path/filepath";"runtime";"slices";"strconv";"sync/atomic";"syscall";"testing")
var ma1176Mode atomic.Int64
func ma1176CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func ma1176ID(i int)string{return fmt.Sprintf("%064x",uint64(i)*0x9e3779b97f4a7c15)}
func ma1176Outcome(t *testing.T,s *Store,opt tierMoveOptions,m int64)([]TierMoveItem,string){
 ma1176Mode.Store(m)
 opt.IDs=slices.Clone(opt.IDs)
 got,e:=s.planTierMove(opt);if e!=nil{return got,e.Error()}
 return got,""
}
func TestMA1176TierPlanShape(t *testing.T){
 for _,n:=range []int{192,4096,16384}{
  for _,request:=range []int{1,128,512,0}{
   if request>n/2{continue}
   t.Run(fmt.Sprint(n,"/",request),func(t *testing.T){
    s:=&Store{root:t.TempDir()}
    var ps packState
    for i:=0;i<n;i++{
      tier:=tierHot
      if i%2==1{tier=tierWarm}
      ps.packs=append(ps.packs,packInfo{id:ma1176ID(i),tier:tier,size:8192+int64(i),records:1+i%37})
    }
    s.packSt.Store(&ps)
    mustOK(t,os.MkdirAll(tierPackDir(s.root,tierWarm),0700))
    // The read-only report detects published presence; it does not adopt
    // or verify target data until Apply. These names are for planning only.
    for i:=0;i<min(32,n/2);i++{mustOK(t,os.WriteFile(filepath.Join(tierPackDir(s.root,tierWarm),ma1176ID(2*i)+packFileSuffix),nil,0600))}
    opt:=tierMoveOptions{From:tierHot,To:tierWarm,All:request==0}
    for i:=request-1;i>=0;i--{opt.IDs=append(opt.IDs,ma1176ID(i*2));if i%5==0{opt.IDs=append(opt.IDs,ma1176ID(i*2))}}
    if request>=128{opt.IDs=append(opt.IDs,ma1176ID(1),ma1176ID(3))}
    want,err:=ma1176Outcome(t,s,opt,0);if err!=""{t.Fatal(err)}
    for pair,order:=range [][3]int64{{0,1,2},{1,2,0},{2,0,1},{0,2,1}}{
     for _,m:=range order{
      var ms0,ms1 runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&ms0);t0:=ma1176CPU()
      count:=5;if n>=16384&&request==0{count=2}
      for j:=0;j<count;j++{
        got,e:=ma1176Outcome(t,s,opt,m)
        if e!=""||!slices.Equal(want,got){t.Fatal("planner report changed",n,request,m,e)}
      }
      d:=ma1176CPU()-t0;runtime.ReadMemStats(&ms1)
      t.Logf("catalog=%d requested=%d pair=%d variant=%d cpu=%d alloc=%d moves=%d",n,request,pair,m,d,ms1.TotalAlloc-ms0.TotalAlloc,len(want))
     }
    }
    malformed:=opt;malformed.All=false;malformed.IDs=append(slices.Clone(opt.IDs),"!x")
    missing:=opt;missing.All=false;missing.IDs=append(slices.Clone(opt.IDs),ma1176ID(n+17000))
    for _,q:=range []tierMoveOptions{malformed,missing}{
      _,e:=ma1176Outcome(t,s,q,0)
      for _,m:=range []int64{1,2}{_,got:=ma1176Outcome(t,s,q,m);if got!=e{t.Fatal("planner error changed",m,got,e)}}
    }
   })
  }
 }
}
func TestMA1176TierPlanNative(t *testing.T){
 g1CDCSpecific(t,"layout")
 dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"));const n=136
 payload:=func(i int)[]byte{return genRandomBytes(int64(117600+i),520<<10)}
 for i:=0;i<n;i++{
  _,e=s.PutObject("b","item-"+strconv.Itoa(i),payload(i),"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
 }
 mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
 st:=s.packSnap();if len(st.packs)<128{t.Fatal("not enough native sealed packs",len(st.packs))}
 opt:=tierMoveOptions{From:tierHot,To:tierWarm,All:true}
 first,err:=ma1176Outcome(t,s,opt,0);if err!=""{t.Fatal(err)}
 for _,m:=range []int64{1,2}{got,e:=ma1176Outcome(t,s,opt,m);if e!=""||!slices.Equal(first,got){t.Fatal("native plan changed",m,e)}}
 h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h);defer server.Close()
 for _,i:=range []int{0,5,15,63,117,135}{
  r:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/item-"+strconv.Itoa(i),nil,map[string]string{"Range":"bytes=4090-8185"})
  b,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
  if r.StatusCode!=206||!bytes.Equal(b,payload(i)[4090:8186]){t.Fatal("signed state changed",i)}
 }
 v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
 t.Logf("sealed=%d moves=%d signed=6",len(st.packs),len(first))
}
