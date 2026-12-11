package main
import("bytes";"fmt";"os";"path/filepath";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1167Enabled atomic.Bool
func ma1167CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1167ScreenScratchIndex(t *testing.T){
 for _,n:=range []int{37,4096,19000}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   path,want:=df62Pack(t,t.TempDir(),n,64)
   for _,hint:=range []int{n,0}{
    w:=new(ma1167IndexScratch);got,e:=w.load(path,hint);mustOK(t,e)
    if !slices.Equal(want,got){t.Fatal("decoded pack rows changed",n,hint)}
   }
   tmp:=filepath.Join(filepath.Dir(path),"entry-copy.pack")
   data,e:=os.ReadFile(path);mustOK(t,e);mustOK(t,os.WriteFile(tmp,data,0600))
   _,_,oldErr:=loadPackFile(tmp);_,e=new(ma1167IndexScratch).load(tmp,n)
   if e==nil||oldErr==nil||e.Error()!=oldErr.Error(){t.Fatal("name verification changed",e,oldErr)}
   for pair:=0;pair<4;pair++{
    for _,on:=range []bool{pair%2==1,pair%2==0}{
     var ms0,ms1 runtime.MemStats;var w ma1167IndexScratch
     runtime.GC();runtime.ReadMemStats(&ms0);t0:=ma1167CPU()
     for i:=0;i<30;i++{
      var es []packEntry;var er error
      if on{es,er=w.load(path,n)}else{_,es,er=loadPackFile(path)}
      mustOK(t,er);if len(es)!=n||es[n-1]!=want[n-1]{t.Fatal("receipt changed")}
     }
     d:=ma1167CPU()-t0;runtime.ReadMemStats(&ms1)
     t.Logf("lane=index records=%d pair=%d variant=%v cpu=%d alloc=%d",n,pair,on,d,ms1.TotalAlloc-ms0.TotalAlloc)
    }
   }
  })
 }
}
func TestMA1167ScreenScratchNative(t *testing.T){
 g1CDCSpecific(t,"layout")
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close();mustOK(t,s.CreateBucket("b"))
 for j:=0;j<10;j++{
  var text bytes.Buffer
  for text.Len()<1<<20 {fmt.Fprintf(&text,"%d %d baseline plain row line content prefix\n",j,text.Len())}
  obj:=text.Bytes()
  if j%3==0{obj=genRandomBytes(int64(7251+j),1<<20)}
  _,e=s.PutObject("b",fmt.Sprintf("item-%02d",j),obj,"application/octet-stream",nil);mustOK(t,e)
  s.sealSegments()
 }
 rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
 live:=rr.liveSet();us:=selectRepackPacks(s.packUsagesLive(live),100,true)
 if len(us)<4{t.Fatal("insufficient sealed pack scope",len(us))}
 opt:=repackOptions{TargetBytes:16<<20,MaxLivePercent:100,MinBenefit:.35,Compress:true,Recompress:true}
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
   t.Logf("lane=screen records=%d pair=%d variant=%v cpu=%d alloc=%d probe=%d keep=%d",len(us),pair,on,d,ms1.TotalAlloc-ms0.TotalAlloc,r.BenefitProbeBytes,len(sel))
  }
 }
 report,e:=s.Verify(true);mustOK(t,e);if !report.OK(){t.Fatal(report.Issues)}
}
