package main
import("bytes";"fmt";"io";"net/http/httptest";"os";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1190Mode atomic.Int64
func ma1187CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1190VerifyWorkspace(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,n:=range []int{32,256,16}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   src:=t.TempDir();s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   payload:=func(i int)[]byte{
    if n!=16{return genRandomBytes(int64(117800+i),(24<<20)/n)}
    var out bytes.Buffer
    for out.Len()<768<<10{fmt.Fprintf(&out,"fixture=%d cursor=%d maintenance repeated file line content %s\n",i,out.Len(),"q")}
    return out.Bytes()[:768<<10]
   }
   for i:=0;i<n;i++{
    _,e=s.PutObject("b",fmt.Sprintf("item-%02d",i),payload(i),"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   if n==16{
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    rep,e:=s.repack(rr,repackOptions{TargetBytes:768<<10,MaxLivePercent:100,Compress:true,Recompress:true});mustOK(t,e)
    if rep.CompressedRecords==0{t.Fatal("compression control not exercised",rep)}
   }
   mustOK(t,s.Close())
   p,e:=tierMove(src,tierMoveOptions{From:tierHot,To:tierWarm,All:true});mustOK(t,e)
   if len(p.Packs)<n&&n!=16{t.Fatal("native move scope too small",len(p.Packs),n)}
   ids:=[]string{};for _,v:=range p.Packs{ids=append(ids,v.ID)}
   for pair,order:=range [][3]int64{{0,1,2},{1,2,0},{2,0,1},{0,2,1}}{
    for _,mode:=range order{
     dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(src)));ma1190Mode.Store(mode)
     var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);start:=ma1187CPU()
     r,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true})
     cpu:=ma1187CPU()-start;runtime.ReadMemStats(&b);mustOK(t,e)
     if !slices.Equal(r.Packs,p.Packs)||r.PacksMoved!=len(ids){t.Fatal("applied plan changed",r,p)}
     retry,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,IDs:slices.Clone(ids),Apply:true});mustOK(t,e)
     if retry.PacksMoved!=0||len(retry.Packs)!=len(ids){t.Fatal("existing destination retry changed",retry)}
     for _,it:=range retry.Packs{if it.Action!="already-moved"{t.Fatal(it)}}
     s,e=OpenStore(dst);mustOK(t,e)
     v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
     for _,i:=range []int{0,n/2,n-1}{
      r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET",fmt.Sprintf("/b/item-%02d",i),nil,map[string]string{"Range":"bytes=4089-8184"})
      got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
      if r.StatusCode!=206||!bytes.Equal(got,payload(i)[4089:8185]){t.Fatal("signed content changed",i)}
     }
     srv.Close();mustOK(t,s.Close());mustOK(t,os.RemoveAll(dst))
     t.Logf("input=%d packs=%d pair=%d variant=%d cpu=%d alloc=%d moved=%d signed=3",n,len(ids),pair,mode,cpu,b.TotalAlloc-a.TotalAlloc,r.BytesMoved)
    }
   }
  })
 }
}
