package main
import("bytes";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"slices";"syscall";"testing";"time")
func lr446Allocated(t *testing.T,dir string)int64{
 var n int64
 e:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{if os.IsNotExist(e){return nil};return e}
  if !d.IsDir(){f,e:=d.Info();if e!=nil{return e};n+=f.Sys().(*syscall.Stat_t).Blocks*512}
  return nil
 });mustOK(t,e);return n
}
func TestLR446WideRecallPricing(t *testing.T){
 g1CDCSpecific(t,"layout")
 const cap int64=2<<20
 for _,name:=range []string{"nginx-1.28.0","zlib-1.4"}{
 for _,fraction:=range []int{25,75,100}{
 for _,mode:=range []string{"sparse","recall"}{
  t.Run(fmt.Sprintf("%s/%d/%s",name,fraction,mode),func(t *testing.T){
   backend:=newDF22Remote(t)
   root:=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
   names:=[]string{name}
   bodies:=map[string][]byte{}
   for _,key:=range names{
    dir:="../../lr430/inputs/";if key=="zlib-1.4"{dir="../../ma1171/inputs/"};data,e:=os.ReadFile(dir+key+".tar.gz");mustOK(t,e)
    bodies[key]=data;_,e=s.PutObject("b",key,data,"application/octet-stream",nil);mustOK(t,e)
    s.sealSegments()
   }
   mustOK(t,s.Close())
   _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   df22Init(t,root,backend,"lr446")
   if mode=="sparse"{remoteDiskCacheBytes=cap}
   s,e=OpenStore(root);mustOK(t,e)
   byKey:=map[string]map[string]bool{}
   st:=s.packSnap()
   mark,e:=s.reachabilityScan(false,func(scope rootScope,bucket,key string,refs []chunkRef){
    if scope!=scopeCurrent||bucket!="b"{return}
    if byKey[key]==nil{byKey[key]=map[string]bool{}}
    for _,c:=range refs{
     h,e:=decodeHexSHA256(c.SHA256);mustOK(t,e)
     loc,ok:=st.lookup(h);if !ok{t.Fatal("unpacked native row",key)}
     byKey[key][st.packs[loc.pack].id]=true
    }
   });mustOK(t,e);if !mark.OK(){t.Fatal(mark.Issues)}
   sizes:=map[string]int64{}
   for _,p:=range st.packs{sizes[p.id]=p.size}
   reachable:=map[string]bool{}
   total:=map[string]int64{}
   for _,key:=range names{
    if len(byKey[key])==0{t.Fatal("missing native pack graph",key)}
    for id:=range byKey[key]{reachable[id]=true;total[key]+=sizes[id]}
   }
   opt:=DefaultRemoteOffloadOptions();opt.Apply=true;opt.BundleBelow=0
   initial,e:=s.remoteOffload(opt);mustOK(t,e)
   if initial.VerifyBytes!=initial.ObjectBytes{t.Fatal("initial transfer proof failed")}
   for _,p:=range s.packSnap().packs{if reachable[p.id]&&remoteBodyAt(p.path)==nil{t.Fatal("hot fixture data not offloaded",p.id)}}
   restart:=func(){
    mustOK(t,s.Close())
    closeRemoteStore(root)
    s,e=OpenStore(root);mustOK(t,e)
   }
   restart()
   var current []string
   for phase:=0;phase<4;phase++{
    key:=name
    var recall,reoffload,verify int64
    rs,e:=remoteStoreFor(root);mustOK(t,e)
    base:=rs.snapshot()
    fit:=total[key]<=cap
    if mode=="recall"{
     intended:=[]string{}
     if fit{for id:=range byKey[key]{intended=append(intended,id)};slices.Sort(intended)}
     if !slices.Equal(current,intended){
      if len(current)>0{
       o:=opt;o.IDs=slices.Clone(current)
       off,e:=s.remoteOffload(o);mustOK(t,e)
       if off.Packs!=len(current)||off.VerifyBytes!=off.ObjectBytes{t.Fatalf("reoffload scope changed %+v",off)}
       reoffload,verify=off.ObjectBytes,off.VerifyBytes
      }
      if len(intended)>0{
       rec,e:=s.remoteRecall(intended,true);mustOK(t,e)
       if rec.Packs!=len(intended){t.Fatal("recall scope changed",rec)}
       recall=rec.Bytes
      }
      current=intended
     }
    }
    afterPlacement:=rs.snapshot()
    h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
    body:=bodies[key]
    n:=len(body)*fraction/100
    status:=206
    head:=map[string]string{"Range":fmt.Sprintf("bytes=0-%d",n-1)}
    if fraction==100{status=200;head=nil}
    for i:=0;i<4;i++{
     response:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+key,nil,head)
     got,e:=io.ReadAll(response.Body);response.Body.Close();mustOK(t,e)
     if response.StatusCode!=status||!bytes.Equal(got,body[:n]){t.Fatal("exact signed read changed",phase,key,i)}
    }
    srv.Close()
    deadline:=time.Now().Add(6*time.Second)
    for rs.ahead.Load()!=0&&time.Now().Before(deadline){time.Sleep(time.Millisecond)}
    if rs.ahead.Load()!=0{t.Fatal("prefetch not quiescent")}
    afterReads:=rs.snapshot()
    disk:=lr446Allocated(t,filepath.Join(root,remoteDiskCacheDir))
    var recalledPhysical int64
    for _,p:=range s.packSnap().packs{
     if !reachable[p.id]||remoteBodyAt(p.path)!=nil{continue}
     f,e:=os.Stat(p.path);mustOK(t,e);recalledPhysical+=f.Sys().(*syscall.Stat_t).Blocks*512
    }
    t.Logf("cap=%d fraction=%d mode=%s phase=%d key=%s fits_len=%v pack_bytes=%d recall=%d reoffload=%d verified=%d cost_in=%d cost_out=%d read_in=%d read_get=%d disk=%d mirror=%d signed=4",cap,fraction,mode,phase,key,fit,total[key],recall,reoffload,verify,afterPlacement.GetBytes-base.GetBytes,afterPlacement.PutBytes-base.PutBytes,afterReads.GetBytes-afterPlacement.GetBytes,afterReads.Gets-afterPlacement.Gets,disk,recalledPhysical)
    restart()
   }
   v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
   mustOK(t,s.Close());closeRemoteStore(root)
  })
 }
 }
 }
}
