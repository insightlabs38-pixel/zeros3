package main
import("bytes";"unsafe";"os";"runtime";"sync/atomic";"syscall";"testing";"time")
var ma1212Mode atomic.Bool
func ma1212CPU()int64{
 var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return (r.Utime.Sec+r.Stime.Sec)*1e9+(r.Utime.Usec+r.Stime.Usec)*1e3
}
func TestMA1212CompactIndex(t *testing.T){
 g1CDCSpecific(t,"layout")
 old:=smallObjectSegments;smallObjectSegments=false;t.Cleanup(func(){smallObjectSegments=old})
 for _,lane:=range []string{"raw","blocked","native"}{
  t.Run(lane,func(t *testing.T){
   corpus:=map[string][]byte{"first":b5Text(121100,3<<20),"second":b5Text(121101,2<<20)}
   if lane=="raw"{for k,path:=range map[string]string{"first":"../../lr430/inputs/curl-8.14.1.tar.gz","second":"../../lr442/inputs/pingora-0.6.0.tar.gz"}{data,e:=os.ReadFile(path);mustOK(t,e);corpus[k]=data}}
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

   seeds:=make([][]byte,0,len(files)*2)
   for _,p:=range files{for _,align:=range []int64{0,8193}{
    b,e:=buildRemoteReadIndex(p.f,p.info.size,p.info.id,align);mustOK(t,e);if len(b)>0{seeds=append(seeds,b)}
   }}
   if len(seeds)==0{t.Fatal("no authentic index data")}
   ma1212Mode.Store(false)
   var want []*remoteReadIndex
   for _,wire:=range seeds{r,e:=parseRemoteReadIndex(wire);mustOK(t,e);want=append(want,r)}
   for pair:=0;pair<6;pair++{for arm:=0;arm<2;arm++{
    compact:=(pair+arm)%2!=0;ma1212Mode.Store(compact)
    var a,b runtime.MemStats;runtime.GC();runtime.ReadMemStats(&a)
    cpuStart,t0:=ma1212CPU(),time.Now()
    var got []*remoteReadIndex
    for rep:=0;rep<128;rep++{
     got=got[:0]
     for _,wire:=range seeds{r,e:=parseRemoteReadIndex(wire);mustOK(t,e);got=append(got,r)}
    }
    cp,wall:=ma1212CPU()-cpuStart,time.Since(t0);runtime.ReadMemStats(&b)
    var modeled int64;var hits int
    for j,ri:=range got{
     pg:=want[j];if ri.ma1212Len()!=pg.ma1212Len()||ri.rawLog!=pg.rawLog||ri.align!=pg.align{t.Fatal("root header changed")}
     modeled+=ri.bytes+int64(cap(ri.starts))*int64(unsafe.Sizeof(int(0)))+int64(cap(ri.entries))*int64(unsafe.Sizeof(remoteReadEntry{}))
     for i:=0;i<ri.ma1212Len();i++{
      x,y:=ri.ma1212Entry(i),pg.ma1212Entry(i)
      r,ok:=ri.find(x.off);if !ok||x.off!=y.off||r.off!=x.off||x.kind!=y.kind||r.kind!=x.kind||!bytes.Equal(x.data,y.data)||!bytes.Equal(x.data,r.data){t.Fatal("exact lookup changed",j,i)}
     }
    }
    t0,cpuStart=time.Now(),ma1212CPU()
    for rep:=0;rep<256;rep++{for j,ri:=range got{
     for _,x:=range want[j].entries{
      if _,ok:=ri.find(x.off);ok{hits++};if _,ok:=ri.find(x.off+1);ok{hits++}
     }
    }}
    searchCPU,searchWall:=ma1212CPU()-cpuStart,time.Since(t0)
    t.Logf("lane=%s pair=%d compact=%t files=%d retained=%d parse_cpu=%d parse_wall=%d alloc=%d mallocs=%d search_cpu=%d search_wall=%d hits=%d",lane,pair,compact,len(seeds),modeled,cp,wall,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,searchCPU,searchWall,hits)
   }}
   ma1212Mode.Store(false)
   for _,p:=range files{mustOK(t,p.f.Close())}
   mustOK(t,s.Close())
  })
 }
}
