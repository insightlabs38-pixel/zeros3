package main
import("bytes";"fmt";"io";"net/http/httptest";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1167Enabled atomic.Bool
func ma1167CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1169DenseScreen(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,sz:=range []int{1024,8192}{
  t.Run(fmt.Sprint(sz),func(t *testing.T){
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close();mustOK(t,s.CreateBucket("b"))
 const n=1024
 for j:=0;j<n;j++{
  data:=ma1169Body(j,sz)
  _,e=s.PutObject("b",fmt.Sprintf("item-%04d",j),data,"application/octet-stream",nil);mustOK(t,e)
  if j%128==127{s.sealSegments()}
 }
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 live:=rr.liveSet()
 compact,e:=s.compactLive(live,compactOptions{TargetBytes:256<<10,MinBytes:6<<10,PackSmall:true});mustOK(t,e)
 t.Logf("compacted moved=%d loose=%d",compact.PacksWritten,compact.LooseChunks)
 us:=selectRepackPacks(s.packUsagesLive(live),100,true)
 if len(us)<4{t.Fatal("insufficient sealed pack scope",len(us),s.packUsagesLive(live))}
 var maxRows int
 for _,u:=range us{maxRows=max(maxRows,u.Records)}
 if maxRows<25{t.Fatal("too few rows per sealed pack",maxRows)}
 opt:=repackOptions{TargetBytes:256<<10,MaxLivePercent:100,MinBenefit:.35,Compress:true,Recompress:true}
 var have []packUsage;var rc RepackResult
 for pair:=0;pair<4;pair++{
  for _,on:=range []bool{pair%2==1,pair%2==0}{
   ma1167Enabled.Store(on)
   var ms0,ms1 runtime.MemStats;runtime.GC();runtime.ReadMemStats(&ms0);t0:=ma1167CPU()
   var r RepackResult;var sel []packUsage
   for i:=0;i<5;i++{
    r=RepackResult{};sel=s.screenRepackBenefit(slices.Clone(us),live,opt,&r)
    if have==nil{have=slices.Clone(sel);rc=r}
    if !slices.Equal(have,sel)||rc.BenefitProbeBytes!=r.BenefitProbeBytes||rc.BenefitSkipped!=r.BenefitSkipped||rc.BenefitSkippedBytes!=r.BenefitSkippedBytes{t.Fatal("screen policy/counters changed",r,rc)}
   }
   d:=ma1167CPU()-t0;runtime.ReadMemStats(&ms1)
   t.Logf("lane=screen size=%d records=%d pair=%d variant=%v cpu=%d alloc=%d probe=%d keep=%d",sz,len(us),pair,on,d,ms1.TotalAlloc-ms0.TotalAlloc,r.BenefitProbeBytes,len(sel))
  }
 }
 report,e:=s.Verify(true);mustOK(t,e);if !report.OK(){t.Fatal(report.Issues)}
   h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h);defer srv.Close()
   for _,j:=range []int{0,7,63,255,511,1023}{
    resp:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET",fmt.Sprintf("/b/item-%04d",j),nil,nil)
    b,e:=io.ReadAll(resp.Body);resp.Body.Close();mustOK(t,e)
    if resp.StatusCode!=200||!bytes.Equal(b,ma1169Body(j,sz)){t.Fatal("signed byte changed",j)}
   }
   t.Logf("fixture size=%d packs=%d widest_rows=%d signed=6",sz,len(us),maxRows)
  })
 }
}

func ma1169Body(j,sz int)[]byte{
 if j%3==1{return genRandomBytes(int64(116900+j),sz)}
 var z bytes.Buffer
 for z.Len()<sz{fmt.Fprintf(&z,"object_%04d local offset=%02x live session pool slot=%d control version %d\n",j,z.Len(),j%37,z.Len()%127)}
 return z.Bytes()[:sz]
}
