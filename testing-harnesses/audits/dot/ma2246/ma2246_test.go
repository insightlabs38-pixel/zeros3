//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
)

func ma2246CPU() int64{
 var x syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&x);e!=nil{panic(e)}
 return (x.Utime.Sec+x.Stime.Sec)*1e9+(x.Utime.Usec+x.Stime.Usec)*1e3
}
func TestMA2246RawViewLocalProof(t *testing.T){
 g1CDCSpecific(t,"layout")
 for _,lane:=range []string{"nginx","zstd","lzrc"}{
  t.Run(lane,func(t *testing.T){
   dir:=""
   if lane=="lzrc"{
    dir,_=df23History(t)
    _,e:=tierRebalance(dir,rebalanceOptions{Apply:true,Compress:true,TargetBytes:defaultPackTargetBytes});mustOK(t,e)
   }else{
    dir=t.TempDir()
    s,e:=OpenStore(dir);mustOK(t,e);mustOK(t,s.CreateBucket("b"))
    gz,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),lane+"-*.tar.gz"));mustOK(t,e)
    slices.Sort(gz);if len(gz)<4{t.Fatal("missing pinned release fixture")}
    for _,p:=range gz{
     b,e:=os.ReadFile(p);mustOK(t,e)
     _,e=s.PutObject("b","r",b,"application/gzip",nil);mustOK(t,e)
    }
    mustOK(t,s.Close())
    _,e=tierMove(dir,tierMoveOptions{From:tierHot,To:tierCold,All:true,Apply:true});mustOK(t,e)
   }
   s,e:=OpenStore(dir);mustOK(t,e);defer s.Close()
   type record struct{p packInfo;b []byte}
   var in []record
   for _,p:=range s.packSnap().packs{
    if p.open||p.tier!=tierCold||p.size>4<<20{continue}
    b,e:=os.ReadFile(p.path);mustOK(t,e)
    in=append(in,record{p,b})
   }
   if len(in)==0{t.Fatal("no real sealed pack fixture")}
   seen:=map[int64][][]byte{}
   for _,off:=range []int64{0,838849}{
    for _,r:=range in{
     out,e:=ma2243BuildRemoteReadIndex(bytes.NewReader(r.b),int64(len(r.b)),r.p.id,off,nil);mustOK(t,e)
     seen[off]=append(seen[off],out)
    }
   }
   for rep:=range 7{
    for arm:=range 2{
     mode:=(rep+arm)%2
     runtime.GC()
     ma2243RawCopiesAvoided.Store(0)
     var before,after runtime.MemStats
     runtime.ReadMemStats(&before)
     start:=ma2246CPU()
     h:=sha256.New()
     for j:=range 4{
      off:=int64(0)
      if j%2==1{off=838849}
      for i,r:=range in{
       var direct []byte
       if mode==1{direct=r.b}
       out,e:=ma2243BuildRemoteReadIndex(bytes.NewReader(r.b),int64(len(r.b)),r.p.id,off,direct);mustOK(t,e)
       if !bytes.Equal(out,seen[off][i]){t.Fatal("proof bytes changed",lane,j,i)}
       h.Write(out)
      }
     }
     cpu:=ma2246CPU()-start
     runtime.ReadMemStats(&after)
     t.Logf("MA2246 row lane=%s rep=%d mode=%d packs=%d alloc=%d cpu=%d avoided=%d output=%x",lane,rep,mode,len(in),after.TotalAlloc-before.TotalAlloc,cpu,ma2243RawCopiesAvoided.Load(),h.Sum(nil))
    }
   }
  })
 }
}
