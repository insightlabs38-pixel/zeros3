//go:build linux

package main

import(
 "bytes"
 "os"
 "runtime"
 "testing"
 "time"
)

type ma2227ReaderAt struct{f *os.File; calls, n int64}
func (x *ma2227ReaderAt) ReadAt(p []byte, at int64)(int,error){
 n,e:=x.f.ReadAt(p,at);x.calls++;x.n+=int64(n);return n,e
}

func TestMA2229SeparateReadIndexAllocations(t *testing.T){
 g1CDCSpecific(t,"layout")
 defer ma2227Mode.Store(0)
 for _,lane:=range []string{"raw","blocked","native"}{
  t.Run(lane,func(t *testing.T){
   var dir string
   switch lane{
   case "raw":dir,_=df22Store(t,12,1_100_000)
   case "blocked":
    dir=t.TempDir()
    st,e:=OpenStore(dir);mustOK(t,e)
    old:=smallObjectSegments;smallObjectSegments=false;defer func(){smallObjectSegments=old}()
    b5PutAll(t,st,map[string][]byte{"a":b5Text(31,3<<20),"b":b5Text(32,2<<20)})
    mustOK(t,st.Close())
    b5Repack(t,dir,repackOptions{BlockLog:14})
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   case "native":
    dir,_=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }
   st,e:=OpenStore(dir);mustOK(t,e);defer st.Close()
   type sample struct{f *os.File;size int64;id string;want [3][]byte}
   var all []sample
   var records,tables,dicts int
   offsets:=[3]int64{0,113,33481}
   ma2227Mode.Store(0)
   for _,p:=range st.packSnap().packs{
    if p.open||p.tier!=tierCold{continue}
    f,e:=os.Open(p.path);mustOK(t,e);defer f.Close()
    x:=sample{f:f,size:p.size,id:p.id}
    for i,off:=range offsets{
     x.want[i],e=buildRemoteReadIndex(f,p.size,p.id,off);mustOK(t,e)
    }
    if len(x.want[0])==0{continue}
    idx,e:=parseRemoteReadIndex(x.want[0]);mustOK(t,e)
    for _,p:=range idx.entries{
     switch p.kind{case remoteReadRaw:records++
     case remoteReadTable:tables++
     case remoteReadRecord:dicts++}
    }
    all=append(all,x)
   }
   if len(all)==0||lane=="raw"&&records==0||lane!="raw"&&tables==0{t.Fatal("nontrivial actual indexed codecs",lane,len(all),records,tables,dicts)}
   t.Logf("MA2229 lane=%s packs=%d raw=%d blocked=%d dict=%d",lane,len(all),records,tables,dicts)
   for rep:=range 7{
    for arm:=range 4{
     mode:=[]int{0,1,4,5}[(arm+rep)%4];ma2227Mode.Store(int32(mode))
     runtime.GC()
     var a,b runtime.MemStats;runtime.ReadMemStats(&a)
     now:=time.Now();var calls,n int64
     for _,p:=range all{
      for i,off:=range offsets{
       r:=&ma2227ReaderAt{f:p.f}
       got,e:=buildRemoteReadIndex(r,p.size,p.id,off);mustOK(t,e)
       if !bytes.Equal(got,p.want[i]){t.Fatal("exact index bytes changed",lane,mode,i)}
       calls+=r.calls;n+=r.n
      }
     }
     wall:=time.Since(now);runtime.ReadMemStats(&b)
     t.Logf("MA2229 row lane=%s rep=%d mode=%d compared=%d reads=%d bytes=%d alloc=%d wall=%d",lane,rep,mode,len(all)*3,calls,n,b.TotalAlloc-a.TotalAlloc,wall.Nanoseconds())
    }
   }
  })
 }
}
