package main
import("archive/tar";"bytes";"compress/gzip";"encoding/json";"fmt";"io";"net/http/httptest";"os";"runtime";"sync/atomic";"syscall";"testing")
var ma1177Mode atomic.Int64
func ma1177CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func ma1177Source(t *testing.T,family string)[][]byte{
 f,e:=os.Open("../../lr430/inputs/"+family+".tar.gz");mustOK(t,e);defer f.Close()
 gz,e:=gzip.NewReader(f);mustOK(t,e);defer gz.Close()
 tr:=tar.NewReader(gz)
 var out [][]byte
 for {
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<800||h.Size>12<<10{continue}
  b,e:=io.ReadAll(tr);mustOK(t,e);out=append(out,b)
  if len(out)==1024{break}
 }
 if len(out)<96{t.Fatal("source population too small",len(out))}
 return out
}
func TestMA1177TierStatus(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,f:=range []string{"curl-8.14.1","nginx-1.28.0"}{
  t.Run(f,func(t *testing.T){
   dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   objs:=ma1177Source(t,f)
   for i,b:=range objs{
    _,e=s.PutObject("b",fmt.Sprintf("item-%04d",i),b,"application/octet-stream",nil);mustOK(t,e)
    if i%32==31{s.sealSegments()}
   }
   s.sealSegments()
   for i:=range 4{
    st:=s.packSnap();var id string
    for _,p:=range st.packs{if p.tier==tierHot&&!p.open&&p.id!=""{id=p.id;break}}
    if id==""{t.Fatal("missing hot pack to move",i)}
    mustOK(t,s.movePack(id,tierHot,tierWarm));mustOK(t,s.reloadPacks())
   }
   prior:=smallObjectSegments
   smallObjectSegments=false
   for i:=range 32{
    _,e=s.PutObject("b",fmt.Sprintf("loose-%04d",i),genRandomBytes(int64(117700+i),2<<10),"application/octet-stream",nil)
    if e!=nil{smallObjectSegments=prior;t.Fatal(e)}
   }
   smallObjectSegments=prior
   mustOK(t,s.Close());s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
   rr,e:=s.computeReachability(false);mustOK(t,e)
   ma1177Mode.Store(0)
   baseline,e:=s.tierStatus(rr);mustOK(t,e)
   if baseline.LooseChunks==0||baseline.Tiers[1].PackCount==0{t.Fatal("missing mixed physical inputs",baseline)}
   want,e:=json.Marshal(baseline);mustOK(t,e)
   check:=func(r reachabilityResult,m int64){
    ma1177Mode.Store(m);got,e:=s.tierStatus(r);mustOK(t,e);b,e:=json.Marshal(got);mustOK(t,e)
    if !bytes.Equal(want,b){t.Fatalf("status mode %d changed\n%s\n%s",m,want,b)}
   }
   legacy:=rr;legacy.tbl=nil;legacy.manTbl=nil;legacy.graphLive=nil
   for _,m:=range []int64{0,1,2,3}{check(legacy,m)}
   for pair,seq:=range [][4]int64{{0,1,2,3},{1,3,0,2},{2,0,3,1},{3,2,1,0}}{
    for _,m:=range seq{
      var a,b runtime.MemStats
      runtime.GC();runtime.ReadMemStats(&a);t0:=ma1177CPU()
      var observed TierStatusResult
      for i:=0;i<20;i++{
       ma1177Mode.Store(m)
       observed,e=s.tierStatus(rr);mustOK(t,e)
      }
      timer:=ma1177CPU()-t0;runtime.ReadMemStats(&b)
      got,e:=json.Marshal(observed);mustOK(t,e);if !bytes.Equal(want,got){t.Fatal("status fields changed",m)}
      t.Logf("family=%s pair=%d variant=%d cpu=%d alloc=%d loose=%d warm=%d",f,pair,m,timer,b.TotalAlloc-a.TotalAlloc,baseline.LooseChunks,baseline.Tiers[1].PackCount)
    }
   }
   var a,b runtime.MemStats
   for pair:=0;pair<4;pair++{
    for _,on:=range []bool{pair%2==1,pair%2==0}{
     runtime.GC();runtime.ReadMemStats(&a);start:=ma1177CPU()
     for i:=0;i<15;i++{
      if on {x,e:=s.reachabilityScan(false,nil);mustOK(t,e);check(x,3)}else{x,e:=s.computeReachability(false);mustOK(t,e);check(x,0)}
     }
     cpu:=ma1177CPU()-start;runtime.ReadMemStats(&b)
     t.Logf("endtoend family=%s pair=%d variant=%v cpu=%d alloc=%d",f,pair,on,cpu,b.TotalAlloc-a.TotalAlloc)
    }
   }
   h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h);defer server.Close()
   for _,i:=range []int{0,len(objs)/2,len(objs)-1}{
    r:=doSignedRequest(t,server.Client(),server.URL,signer,"GET",fmt.Sprintf("/b/item-%04d",i),nil,nil)
    b,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
    if r.StatusCode!=200||!bytes.Equal(b,objs[i]){t.Fatal("signed input changed",i)}
   }
   v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
  })
 }
}
