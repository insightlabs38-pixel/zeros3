package main
import("archive/tar";"bytes";"compress/gzip";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"runtime";"strings";"sync/atomic";"time";"slices";"syscall";"testing")
var lr443Cap,lr443Policy,lr443TrainerRows atomic.Int64
var lr443Live *liveSet
func lr443CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
type lr443Object struct{name string;data []byte}
func lr443Corpus(t *testing.T,arc string)[]lr443Object{
 t.Helper()
 var rows []lr443Object
 f,e:=os.Open(arc);mustOK(t,e);defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 tr:=tar.NewReader(g)
 for {
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<512||h.Size>4<<10{continue}
  if !strings.HasSuffix(h.Name,".c")&&!strings.HasSuffix(h.Name,".h")&&!strings.HasSuffix(h.Name,".txt")&&!strings.HasSuffix(h.Name,".md")&&!strings.HasSuffix(h.Name,".3")&&!strings.HasSuffix(h.Name,".rs")&&!strings.HasSuffix(h.Name,".lua")&&!strings.HasSuffix(h.Name,".jq"){continue}
  b,e:=io.ReadAll(tr);mustOK(t,e)
  rows=append(rows,lr443Object{fmt.Sprintf("obj-%04d",len(rows)),b})
 }
 return rows
}
func lr443Packs(t *testing.T,root string)(count int,bytes,alloc int64){
 e:=filepath.WalkDir(root,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if !d.IsDir()&&isPackFileName(d.Name()){
   f,e:=d.Info();if e!=nil{return e};count++;bytes+=f.Size();alloc+=f.Sys().(*syscall.Stat_t).Blocks*512
  }
  return nil
 });mustOK(t,e);return
}
func TestLR443TrainingHoldout(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","1")
 root:="../../lr442/inputs/"
 cases:=[]struct{name string;inputs []string;random bool}{
  {"lua-libpng",[]string{root+"lua-5.5.1.tar.gz",root+"libpng-1.6.51.tar.gz"},false},
  {"jq-pingora",[]string{root+"jq-1.8.1.tar.gz",root+"pingora-0.6.0.tar.gz"},false},
  {"wide-transfer",[]string{"../../lr430/inputs/curl-8.14.1.tar.gz",root+"pingora-0.6.0.tar.gz"},false},
  {"matched-random",[]string{root+"jq-1.8.1.tar.gz",root+"pingora-0.6.0.tar.gz"},true},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){
  var objs []lr443Object
  for _,a:=range c.inputs{for _,x:=range lr443Corpus(t,a){x.name=fmt.Sprintf("obj-%04d",len(objs));objs=append(objs,x)}}
  if len(objs)<48{t.Fatal("insufficient small source members",len(objs))}
  if c.random{for i:=range objs{objs[i].data=genRandomBytes(int64(44000+i),len(objs[i].data))}}
  source:=t.TempDir();s,e:=OpenStore(source);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  for _,x:=range objs{_,e=s.PutObject("b",x.name,x.data,"application/octet-stream",nil);mustOK(t,e)}
  s.sealSegments()
  mustOK(t,s.Close())
  beforeN,beforeB,beforeA:=lr443Packs(t,source)
  if beforeN==0{t.Fatal("mandatory sealed source pack not found")}
  for rep,seq:=range [][6]int64{{4,5,6,16,17,18},{5,4,17,6,18,16},{16,18,17,4,6,5}}{
   for _,cap:=range seq{
    budget:=cap;if cap>=16{budget=16}else{budget=4}
    lr443Cap.Store(budget);lr443Policy.Store(cap-budget);lr443TrainerRows.Store(0)
    dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(source)))
    s,e=OpenStore(dst);mustOK(t,e)
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e);lr443Live=rr.liveSet()
    var ms0,ms1 runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&ms0);start:=lr443CPU()
    r,e:=s.repack(rr,repackOptions{TargetBytes:2<<20,MaxLivePercent:100,Compress:true,Recompress:true})
    cpu:=lr443CPU()-start;runtime.ReadMemStats(&ms1);mustOK(t,e)
    mustOK(t,s.Close());s,e=OpenStore(dst);mustOK(t,e)
    n,b,a:=lr443Packs(t,dst)
    var context,uses,meta,obj,metaBytes,objBytes int
    mark,e:=s.reachabilityScan(false,nil);mustOK(t,e);live:=mark.liveSet()
    for _,p:=range s.packSnap().packs{
      if p.open{continue}
      _,entries,e:=loadPackFile(p.path);mustOK(t,e)
      for _,x:=range entries{
       if x.codec==packCodecPresetDict{context+=int(x.stored)}
       if x.codec==packCodecPreset{uses++;if live.hasManifest(x.sha){meta++;metaBytes+=int(x.stored)}else{obj++;objBytes+=int(x.stored)}}
      }
    }
    h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
    var durations []int64
    for i:=0;i<96;i++{
     j:=(i*59+2)%len(objs);x:=objs[j]
     hd:=map[string]string{};status:=200;want:=x.data
     if i%2==1{hd["Range"]="bytes=32-287";status=206;want=x.data[32:288]}
     ts:=time.Now()
     res:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/"+x.name,nil,hd)
     body,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
     durations=append(durations,time.Since(ts).Nanoseconds())
     if res.StatusCode!=status||!bytes.Equal(want,body){t.Fatal("signed replay changed",x.name,i)}
    }
    first:=durations[0]
    slices.Sort(durations)
    v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
    server.Close();mustOK(t,s.Close());mustOK(t,os.RemoveAll(dst))
    t.Logf("family=%s pair=%d cap=%d objs=%d packs_before=%d before=%d alloc_before=%d packs_after=%d after=%d alloc_after=%d context=%d preset_used=%d written=%d cpu=%d alloc=%d signed=96 train_rows=%d meta=%d obj=%d meta_bytes=%d obj_bytes=%d first=%d p95=%d",c.name,rep,cap,len(objs),beforeN,beforeB,beforeA,n,b,a,context,uses,r.BytesWritten,cpu,ms1.TotalAlloc-ms0.TotalAlloc,lr443TrainerRows.Load(),meta,obj,metaBytes,objBytes,first,durations[90])
   }
  }
 })}
}
