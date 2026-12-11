package main
import("bytes";"fmt";"io";"net/http/httptest";"os";"runtime";"slices";"syscall";"time";"testing")
type ma1182Mark struct{cpu int64;wall time.Time}
type ma1182Time struct{cpu,wall,calls int64}
var ma1182Times map[string]ma1182Time
func ma1182Now()ma1182Mark{return ma1182Mark{ma1178CPU(),time.Now()}}
func ma1182End(name string,m ma1182Mark){
 if ma1182Times==nil{return}
 d:=ma1182Times[name];d.cpu+=ma1178CPU()-m.cpu;d.wall+=time.Since(m.wall).Nanoseconds();d.calls++
 ma1182Times[name]=d
}
func ma1178CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1182TierProfile(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,n:=range []int{1,32,256}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   src:=t.TempDir();s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   payload:=func(i int)[]byte{return genRandomBytes(int64(117800+i),(24<<20)/n)}
   for i:=0;i<n;i++{
    _,e=s.PutObject("b",fmt.Sprintf("item-%02d",i),payload(i),"application/octet-stream",nil);mustOK(t,e);s.sealSegments()
   }
   mustOK(t,s.Close())
   p,e:=tierMove(src,tierMoveOptions{From:tierHot,To:tierWarm,All:true});mustOK(t,e)
   if len(p.Packs)<n{t.Fatal("native move scope too small",len(p.Packs),n)}
   ids:=[]string{};for _,v:=range p.Packs{ids=append(ids,v.ID)}
   for pair:=0;pair<3;pair++{
    {
     dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(src)));ma1182Times=make(map[string]ma1182Time)
     var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a);start:=ma1178CPU()
     r,e:=tierMove(dst,tierMoveOptions{From:tierHot,To:tierWarm,All:true,Apply:true})
     cpu:=ma1178CPU()-start;runtime.ReadMemStats(&b);mustOK(t,e)
     for _,phase:=range []string{"plan","source_lookup","copy_stage","staged_verify","published_check","locator_append","final_reload"}{
      a:=ma1182Times[phase]
      t.Logf("packs=%d pair=%d phase=%s count=%d phase_cpu=%d phase_wall=%d",len(ids),pair,phase,a.calls,a.cpu,a.wall)
     }
     ma1182Times=nil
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
     t.Logf("packs=%d pair=%d cpu=%d alloc=%d moved=%d signed=3",len(ids),pair,cpu,b.TotalAlloc-a.TotalAlloc,r.BytesMoved)
    }
   }
  })
 }
}
