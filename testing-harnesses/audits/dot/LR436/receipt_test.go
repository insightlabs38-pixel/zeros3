package main
import(
 "bytes"; "fmt"; "io"; "io/fs"; "net/http"; "net/http/httptest"; "path/filepath"; "syscall"; "testing"; "time"
)
func lr436Corpus(frac int,order string)[]byte{
 const size=8<<20
 n:=size*frac/100
 var text bytes.Buffer
 for i:=0;text.Len()<n;i++{
  fmt.Fprintf(&text,"shard=%04d key=%016d event=%04d state=running message=small completed request bytes=%d\n",i%24,i,i*7919%1000,32+i%128)
 }
 a:=text.Bytes()[:n];b:=genRandomBytes(436,size-n)
 if order=="front"{return append(append([]byte(nil),a...),b...)}
 if order=="back"{return append(append([]byte(nil),b...),a...)}
 const tile=256<<10
 c:=make([]byte,0,size)
 for len(a)+len(b)>0{
  na,nb:=min(len(a),tile*frac/100),min(len(b),tile*(100-frac)/100)
  c=append(c,a[:na]...);a=a[na:]
  c=append(c,b[:nb]...);b=b[nb:]
 }
 return c
}
func lr436PackBytes(t *testing.T,dir string)(int,int64,int64){
 t.Helper()
 var n int
 var size,allocated int64
 e:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{
  if err!=nil{return err}
  if d.IsDir()||!isPackFileName(d.Name()){return nil}
  fi,err:=d.Info();if err!=nil{return err}
  st,ok:=fi.Sys().(*syscall.Stat_t);if !ok{return fmt.Errorf("no blocks for %s",d.Name())}
  n++;size+=fi.Size();allocated+=st.Blocks*512
  return nil
 })
 mustOK(t,e)
 return n,size,allocated
}
func TestLR436RepackProbeLayout(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,frac:=range []int{0,30,60,100}{
  orders:=[]string{"front","back","stripe"}
  if frac==0||frac==100{orders=orders[:1]}
  for _,order:=range orders{
   raw:=lr436Corpus(frac,order)
   for _,policy:=range []string{"default","all","screen"}{
    t.Run(fmt.Sprintf("%d/%s/%s",frac,order,policy),func(t *testing.T){
     dir:=t.TempDir();s,e:=OpenStore(dir);mustOK(t,e)
     mustOK(t,s.CreateBucket("b"))
     _,e=s.PutObject("b","archive.bin",raw,"application/octet-stream",nil);mustOK(t,e)
     mustOK(t,s.Close())
     s,e=OpenStore(dir);mustOK(t,e)
     n0,b0,a0:=lr436PackBytes(t,dir)
     if n0==0||b0<int64(len(raw))/2{t.Fatal("missing raw pack scope",n0,b0,len(raw))}
     rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
     opt:=repackOptions{TargetBytes:16<<20,MaxLivePercent:50}
     if policy!="default"{opt.MaxLivePercent=100;opt.Compress=true;opt.Recompress=true}
     if policy=="screen"{opt.MinBenefit=0.35}
     t0:=time.Now();res,e:=s.repack(rr,opt);dt:=time.Since(t0);mustOK(t,e)
     n1,b1,a1:=lr436PackBytes(t,dir)
     mustOK(t,s.Close())
     s,e=OpenStore(dir);mustOK(t,e);defer s.Close()
     h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h);defer srv.Close()
     read:=func(pos,n int,whole bool){
      headers:=map[string]string{};want:=http.StatusOK
      if !whole{headers["Range"]=fmt.Sprintf("bytes=%d-%d",pos,pos+n-1);want=http.StatusPartialContent}
      response:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/archive.bin",nil,headers)
      b,e:=io.ReadAll(response.Body);response.Body.Close();mustOK(t,e)
      if response.StatusCode!=want||!bytes.Equal(b,raw[pos:pos+n]){t.Fatal("repacked object bytes changed",pos,n,response.StatusCode)}
     }
     read(0,len(raw),true)
     for _,x:=range []int{0,len(raw)/4,len(raw)/2,len(raw)-4096}{read(x,4096,false)}
     report,e:=s.Verify(true);mustOK(t,e)
     if !report.OK(){t.Fatal(report.Issues)}
     t.Logf("frac=%d order=%s policy=%s pack_before=%d pack_after=%d bytes_before=%d bytes_after=%d allocated_before=%d allocated_after=%d rewrite=%d skipped=%d probe=%d written=%d reclaimed=%d elapsed=%d signed_ranges=4 signed_whole=1",frac,order,policy,n0,n1,b0,b1,a0,a1,res.PacksRewritten,res.BenefitSkipped,res.BenefitProbeBytes,res.BytesWritten,res.BytesReclaimed,dt.Nanoseconds())
    })
   }
  }
 }
}
