package main
import("bytes";"fmt";"net/http/httptest";"io";"os";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1214Projection atomic.Bool
func ma1214CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1214ProjectedSpan(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 for _,lane:=range []string{"blocked","native"}{
  t.Run(lane,func(t *testing.T){
   corpus:=map[string][]byte{"first":b5Text(121100,3<<20),"second":b5Text(121101,2<<20)}

   var root string
   if lane=="native"{root=df23Native(t,corpus)}else{
    root=t.TempDir();s,e:=OpenStore(root);mustOK(t,e);b5PutAll(t,s,corpus);mustOK(t,s.Close())
    if lane=="blocked"{b5Repack(t,root,repackOptions{BlockLog:14,TargetBytes:4<<20})}
    _,e=tierMove(root,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   }
   s,e:=OpenStore(root);mustOK(t,e)
   type pack struct{f *os.File;info packInfo}
   var files []pack
   for _,p:=range s.packSnap().packs{if p.tier==tierCold{f,e:=os.Open(p.path);mustOK(t,e);files=append(files,pack{f,p})}}
   if len(files)==0{t.Fatal("no cold packs")}
   type table struct{data []byte;e packEntry}
   var entries []table
   for _,p:=range files{
    es,_,e:=readPackLayout(p.f,p.info.size);mustOK(t,e)
    for _,e:=range es{if isBlockedCodec(e.codec){
     data:=make([]byte,e.stored)
     _,err:=p.f.ReadAt(data,int64(e.off));mustOK(t,err)
     entries=append(entries,table{data,e})
    }}
   }
   if len(entries)==0{t.Fatal("no valid native tables",lane)}
   want:=make([]remotePackWireSpan,0,len(entries)*8)
   for _,r:=range entries{
    n:=int64(r.e.logical)
    for i:=int64(0);i<8;i++{
     lo:=n*i/8;hi:=min(n,lo+4096+i*503)
     b,err:=parsePackBlocksCodec(r.e.codec,r.data,int(r.e.stored),r.e.logical);mustOK(t,err)
     first,last:=int(lo>>b.log),int((hi-1)>>b.log)
     want=append(want,remotePackWireSpan{lo:lo,hi:hi,start:b.offs[first],end:b.offs[last]+int(b.lens[last]&^packBlockRaw)})
    }
   }
   for pair:=0;pair<7;pair++{for arm:=0;arm<2;arm++{
    projection:=(pair+arm)%2!=0
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    cpuStart,t0:=ma1214CPU(),time.Now()
    for pass:=0;pass<96;pass++{for j,r:=range entries{for i:=0;i<8;i++{
     expected:=want[j*8+i];v:=remotePackWireSpan{lo:expected.lo,hi:expected.hi}
     if projection{
      _,e:=parsePackBlockProof(r.e.codec,r.data,int(r.e.stored),r.e.logical,&v);mustOK(t,e)
     }else{
      blk,e:=parsePackBlocksCodec(r.e.codec,r.data,int(r.e.stored),r.e.logical);mustOK(t,e)
      first,last:=int(v.lo>>blk.log),int((v.hi-1)>>blk.log)
      v.start,v.end=blk.offs[first],blk.offs[last]+int(blk.lens[last]&^packBlockRaw)
     }
     if v!=expected{t.Fatal("byte range changed",j,i,v,expected)}
    }}}
    cpu,wall:=ma1214CPU()-cpuStart,time.Since(t0);runtime.ReadMemStats(&b)
    t.Logf("lane=%s pair=%d project=%t records=%d probes=%d cpu=%d wall=%d alloc=%d mallocs=%d",lane,pair,projection,len(entries),len(want)*96,cpu,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
   }}
   for _,p:=range files{mustOK(t,p.f.Close())};mustOK(t,s.Close())
   ma1214Projection.Store(true)
   backend:=newDF22Remote(t); s=df23Offload(t,root,backend,"")
   h,signer:=newTestServerAndSignerFor(t,s);srv:=httptest.NewServer(h)
   for k,body:=range corpus{for i:=0;i<8;i++{
    a:=len(body)/2+i*114876%int(len(body)/3)
    r:=doSignedRequest(t,srv.Client(),srv.URL,signer,"GET","/b/"+k,nil,map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,a+4095)})
    got,e:=io.ReadAll(r.Body);r.Body.Close();mustOK(t,e);if r.StatusCode!=206||!bytes.Equal(got,body[a:a+4096]){t.Fatal("signed bytes changed",k,i)}
   }}
   srv.Close(); mustOK(t,s.Close());closeRemoteStore(root);ma1214Projection.Store(false)
  })
 }
}
