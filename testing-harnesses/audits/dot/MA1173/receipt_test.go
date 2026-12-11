package main
import("bytes";"compress/gzip";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"slices";"strconv";"testing")
func ma1173PackIDs(t *testing.T,root string)[]string{
 t.Helper()
 var out []string
 e:=filepath.WalkDir(root,func(p string,d fs.DirEntry,e error)error{
  if e!=nil{return e};if !d.IsDir()&&isPackFileName(d.Name()){key,e:=filepath.Rel(root,p);if e!=nil{return e};out=append(out,key)};return nil
 });mustOK(t,e);slices.Sort(out);return out
}
func ma1173Tar(t *testing.T,name string)[]byte{
 t.Helper()
 f,e:=os.Open("../../ma1171/inputs/"+name+".tar.gz");mustOK(t,e);defer f.Close()
 z,e:=gzip.NewReader(f);mustOK(t,e);defer z.Close()
 b,e:=io.ReadAll(z);mustOK(t,e);return b
}
func TestMA1173SerialProbeReuse(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,kind:=range []string{"zlib-1.4","sqlite-autoconf-3550000","rejected","blocked"}{
  t.Run(kind,func(t *testing.T){
   var b []byte
   if kind=="rejected"{b=genRandomBytes(921173,6<<20)}else if kind=="blocked"{b=ma1173Tar(t,"zlib-1.4")}else{b=ma1173Tar(t,kind)}
   src:=t.TempDir()
   s,e:=OpenStore(src);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   _,e=s.PutObject("b","artifact.tar",b,"application/octet-stream",nil);mustOK(t,e);mustOK(t,s.Close())
   if len(ma1173PackIDs(t,src))==0{t.Fatal("no sealed source")}
   var wantIDs []string;var wantProbe,wantWritten int64;var wantSkip int
   for _,workers:=range []int{3,1,1}{
    t.Setenv("ZEROS3_MAINT_WORKERS",strconv.Itoa(workers))
    dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(src)))
    s,e=OpenStore(dst);mustOK(t,e)
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    opt:=repackOptions{TargetBytes:32<<20,MaxLivePercent:100,Compress:true,Recompress:true,MinBenefit:.35}
    if kind=="blocked"{opt.BlockLog=14}
    dry:=opt;dry.DryRun=true
    d,e:=s.repack(rr,dry);mustOK(t,e)
    r,e:=s.repack(rr,opt);mustOK(t,e)
    ids:=ma1173PackIDs(t,dst)
    if wantIDs==nil{wantIDs,wantProbe,wantWritten,wantSkip=ids,r.BenefitProbeBytes,r.BytesWritten,r.BenefitSkipped}
    if !slices.Equal(ids,wantIDs)||r.BenefitProbeBytes!=wantProbe||r.BytesWritten!=wantWritten||r.BenefitSkipped!=wantSkip ||r.BenefitProbeBytes!=d.BenefitProbeBytes {t.Fatal("physical repack changed",ids,wantIDs,r.BenefitProbeBytes,wantProbe,r.BytesWritten,wantWritten,d.BenefitProbeBytes)}
    mustOK(t,s.Close());s,e=OpenStore(dst);mustOK(t,e)
    v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    for _,i:=range []int{-1,0,len(b)/2,len(b)-4096}{
     hd:=map[string]string{};status:=200;want:=b
     if i>=0{hd["Range"]=fmt.Sprintf("bytes=%d-%d",i,i+4095);status=206;want=b[i:i+4096]}
     r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/artifact.tar",nil,hd)
     got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e)
     if r.StatusCode!=status||!bytes.Equal(got,want){t.Fatal("native reopen mismatch",kind,i,r.StatusCode)}
    }
    srv.Close();mustOK(t,s.Close())
    t.Logf("kind=%s workers=%d packs=%d bytes_written=%d probe=%d signed=4",kind,workers,len(ids),r.BytesWritten,r.BenefitProbeBytes)
   }
  })
 }
}
func TestMA1173MemoBoundary(t *testing.T){
 var memo,pending repackProbeMemo
 var a,b,c [32]byte;a[0],b[0],c[0]=1,2,3
 stream:=bytes.Repeat([]byte{7},200<<10)
 pending.add(a,1<<20,stream,packCodecDeflate,0)
 pending.add(b,1<<20,stream,packCodecDeflate,0)
 pending.add(c,1024,nil,packCodecRaw,0)
 memo.accept(&pending)
 stream[0]=42
 if memo.cost>256<<10||len(memo.items)!=2||memo.items[a].payload[0]!=7||memo.items[c].payload!=nil {t.Fatal("memo retention/ownership changed",memo.cost,len(memo.items))}
}
