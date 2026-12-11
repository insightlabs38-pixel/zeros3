package main
import("bytes";"compress/gzip";"io";"io/fs";"net/http";"net/http/httptest";"os";"path/filepath";"runtime";"slices";"sync/atomic";"syscall";"testing")
var ma1168Enabled atomic.Bool
var ma1168ReuseCount,ma1168ReuseBytes,ma1168Retained atomic.Int64
func ma1168CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func ma1168IDs(t *testing.T,dir string)[]string{
 var out []string
 e:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{if err!=nil{return err};if !d.IsDir()&&isPackFileName(d.Name()){r,e:=filepath.Rel(dir,path);if e!=nil{return e};out=append(out,r)};return nil})
 mustOK(t,e);slices.Sort(out);return out
}
func TestMA1171BudgetProbe(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,kind:=range []string{"zlib-1.4","sqlite-autoconf-3550000","curl-8.14.1"}{
  t.Run(kind,func(t *testing.T){
   t.Setenv("ZEROS3_MAINT_WORKERS","1")
   payload:=ma1170Tar(t,kind)
   src:=t.TempDir()
   s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"));_,e=s.PutObject("b","archive.bin",payload,"application/octet-stream",nil);mustOK(t,e);mustOK(t,s.Close())
   if len(ma1168IDs(t,src))==0{t.Fatal("missing sealed source")}
   var wantIDs []string;var w RepackResult
   orders:=[][4]int64{{0,64,512,256},{64,256,0,512},{256,512,64,0},{512,0,256,64},{256,0,512,64},{0,256,64,512}}
   for rep,order:=range orders{
    for _,kb:=range order{
     on:=kb>0;ma1171Budget.Store(kb<<10)
     d:=t.TempDir();mustOK(t,os.CopyFS(d,os.DirFS(src)))
     s,e=OpenStore(d);mustOK(t,e)
     rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
     opt:=repackOptions{TargetBytes:32<<20,MaxLivePercent:100,MinBenefit:.35,Compress:true,Recompress:true}
     ma1168Enabled.Store(on);ma1168Retained.Store(0);ma1168ReuseCount.Store(0);ma1168ReuseBytes.Store(0)
     runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);t0:=ma1168CPU()
     r,e:=s.repack(rr,opt);mustOK(t,e);cpu:=ma1168CPU()-t0;runtime.ReadMemStats(&b)
     ids:=ma1168IDs(t,d);if wantIDs==nil{wantIDs=ids;w=r}
     if !slices.Equal(wantIDs,ids)||w.BenefitProbeBytes!=r.BenefitProbeBytes||w.BenefitSkippedBytes!=r.BenefitSkippedBytes||w.BytesWritten!=r.BytesWritten||w.RecordsCopied!=r.RecordsCopied{t.Fatal("physical identity or work changed",wantIDs,ids)}
     mustOK(t,s.Close());s,e=OpenStore(d);mustOK(t,e)
     h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
     get:=func(hd map[string]string,want []byte,status int){resp:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/archive.bin",nil,hd);data,e:=io.ReadAll(resp.Body);resp.Body.Close();mustOK(t,e);if !bytes.Equal(data,want)||resp.StatusCode!=status{t.Fatal("replay changed")}}
     get(nil,payload,http.StatusOK);get(map[string]string{"Range":"bytes=65530-69625"},payload[65530:69626],http.StatusPartialContent)
     server.Close()
     v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
     mustOK(t,s.Close())
     mustOK(t,os.RemoveAll(d))
     t.Logf("kind=%s budget=%d pair=%d variant=%v cpu=%d alloc=%d probe=%d memo_read=%d memo_hits=%d memo_charge=%d written=%d",kind,kb,rep,on,cpu,b.TotalAlloc-a.TotalAlloc,r.BenefitProbeBytes,ma1168ReuseBytes.Load(),ma1168ReuseCount.Load(),ma1168Retained.Load(),r.BytesWritten)
    }
   }
  })
 }
}
var ma1171Budget atomic.Int64
func ma1170Tar(t *testing.T,name string)[]byte{
 t.Helper()
 dir:="../../ma1171/inputs/";if name=="curl-8.14.1"{dir="../../lr430/inputs/"}
 f,e:=os.Open(dir+name+".tar.gz");mustOK(t,e);defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 b,e:=io.ReadAll(g);mustOK(t,e);return b
}
