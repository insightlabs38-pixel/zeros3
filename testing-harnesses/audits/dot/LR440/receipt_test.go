package main
import("archive/tar";"bytes";"compress/gzip";"fmt";"io";"io/fs";"net/http/httptest";"os";"path/filepath";"runtime";"strings";"sync/atomic";"syscall";"testing")
var lr440Cap atomic.Int64
func lr440CPU()int64{
 var r syscall.Rusage
 if syscall.Getrusage(syscall.RUSAGE_SELF,&r)!=nil{return 0}
 return int64(r.Utime.Sec+r.Stime.Sec)*1e9+int64(r.Utime.Usec+r.Stime.Usec)*1000
}
type lr440Object struct{name string;data []byte}
func lr440Corpus(t *testing.T,arc string)[]lr440Object{
 t.Helper()
 var rows []lr440Object
 f,e:=os.Open(arc);mustOK(t,e);defer f.Close()
 g,e:=gzip.NewReader(f);mustOK(t,e);defer g.Close()
 tr:=tar.NewReader(g)
 for {
  h,e:=tr.Next();if e==io.EOF{break};mustOK(t,e)
  if h.Typeflag!=tar.TypeReg||h.Size<512||h.Size>4<<10{continue}
  if !strings.HasSuffix(h.Name,".c")&&!strings.HasSuffix(h.Name,".h")&&!strings.HasSuffix(h.Name,".txt")&&!strings.HasSuffix(h.Name,".md")&&!strings.HasSuffix(h.Name,".3"){continue}
  b,e:=io.ReadAll(tr);mustOK(t,e)
  rows=append(rows,lr440Object{fmt.Sprintf("obj-%04d",len(rows)),b})
 }
 return rows
}
func lr440Packs(t *testing.T,root string)(count int,bytes,alloc int64){
 e:=filepath.WalkDir(root,func(path string,d fs.DirEntry,e error)error{
  if e!=nil{return e}
  if !d.IsDir()&&isPackFileName(d.Name()){
   f,e:=d.Info();if e!=nil{return e};count++;bytes+=f.Size();alloc+=f.Sys().(*syscall.Stat_t).Blocks*512
  }
  return nil
 });mustOK(t,e);return
}
func TestLR440PresetSize(t *testing.T){
 g1CDCSpecific(t,"layout")
 t.Setenv("ZEROS3_MAINT_WORKERS","1")
 root:="../../lr430/inputs/"
 cases:=[]struct{name string;inputs []string;random bool}{
  {"curl",[]string{root+"curl-8.14.1.tar.gz"},false},
  {"mixed",[]string{root+"nginx-1.28.0.tar.gz","../../ma1171/inputs/zlib-1.4.tar.gz"},false},
  {"random",[]string{root+"curl-8.14.1.tar.gz"},true},
 }
 for _,c:=range cases{t.Run(c.name,func(t *testing.T){
  var objs []lr440Object
  for _,a:=range c.inputs{for _,x:=range lr440Corpus(t,a){x.name=fmt.Sprintf("obj-%04d",len(objs));objs=append(objs,x)}}
  if len(objs)<48{t.Fatal("insufficient small source members",len(objs))}
  if c.random{for i:=range objs{objs[i].data=genRandomBytes(int64(44000+i),len(objs[i].data))}}
  source:=t.TempDir();s,e:=OpenStore(source);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
  for _,x:=range objs{_,e=s.PutObject("b",x.name,x.data,"application/octet-stream",nil);mustOK(t,e)}
  s.sealSegments()
  mustOK(t,s.Close())
  beforeN,beforeB,beforeA:=lr440Packs(t,source)
  if beforeN==0{t.Fatal("mandatory sealed source pack not found")}
  for rep,seq:=range [][5]int64{{-1,4,16,8,32},{4,16,8,32,-1},{16,8,32,-1,4}}{
   for _,cap:=range seq{
    actual:=cap<<10;if cap==16{actual=0};lr440Cap.Store(actual)
    dst:=t.TempDir();mustOK(t,os.CopyFS(dst,os.DirFS(source)))
    s,e=OpenStore(dst);mustOK(t,e)
    rr,e:=s.reachabilityScan(false,nil);mustOK(t,e)
    var ms0,ms1 runtime.MemStats
    runtime.GC();runtime.ReadMemStats(&ms0);start:=lr440CPU()
    r,e:=s.repack(rr,repackOptions{TargetBytes:2<<20,MaxLivePercent:100,Compress:true,Recompress:true})
    cpu:=lr440CPU()-start;runtime.ReadMemStats(&ms1);mustOK(t,e)
    mustOK(t,s.Close());s,e=OpenStore(dst);mustOK(t,e)
    n,b,a:=lr440Packs(t,dst)
    var context,uses int
    for _,p:=range s.packSnap().packs{
      if p.open{continue}
      _,entries,e:=loadPackFile(p.path);mustOK(t,e)
      for _,x:=range entries{
       if x.codec==packCodecPresetDict{context+=int(x.stored)}
       if x.codec==packCodecPreset{uses++}
      }
    }
    v,e:=s.Verify(true);mustOK(t,e);if !v.OK(){t.Fatal(v.Issues)}
    h,signer:=newTestServerAndSignerFor(t,s);server:=httptest.NewServer(h)
    for _,j:=range []int{0,len(objs)/3,2*len(objs)/3,len(objs)-1}{
     x:=objs[j]
     for _,whole:=range []bool{true,false}{
      hd:=map[string]string{};status:=200;want:=x.data
      if !whole{hd["Range"]="bytes=32-287";status=206;want=x.data[32:288]}
      res:=doSignedRequest(t,server.Client(),server.URL,signer,"GET","/b/"+x.name,nil,hd)
      b,e:=io.ReadAll(res.Body);res.Body.Close();mustOK(t,e)
      if res.StatusCode!=status||!bytes.Equal(want,b){t.Fatal("signed replay changed",x.name,whole)}
     }
    }
    server.Close();mustOK(t,s.Close());mustOK(t,os.RemoveAll(dst))
    t.Logf("family=%s pair=%d cap=%d objs=%d packs_before=%d before=%d alloc_before=%d packs_after=%d after=%d alloc_after=%d context=%d preset_used=%d written=%d cpu=%d alloc=%d signed=8",c.name,rep,cap,len(objs),beforeN,beforeB,beforeA,n,b,a,context,uses,r.BytesWritten,cpu,ms1.TotalAlloc-ms0.TotalAlloc)
   }
  }
 })}
}
