package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "testing"
)

func ma3420Model(entries []packEntry,size int64,bound int)[]packEntry{
 var out []packEntry
 for i,e:=range entries{
    out=append(out,e)
    if i==63&&bound!=0{
       observed:=int64(e.off)+int64(e.stored)-packHeaderSize
       if observed<=0{continue}
       // Same information and prefix verification the scanner would have.
       n:=int(min(int64(bound),(size-packHeaderSize)*64/observed))
       if n>cap(out){out=slices.Grow(out,n-len(out))}
    }
 }
 return out
}
func TestMA3420SegmentReservationPrice(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 for _,shape:=range []string{"tiny","alternating","tiny-first","wide-first"}{
  t.Run(shape,func(t *testing.T){
     d:=t.TempDir()
     s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
     mustOK(t,s.CreateBucket("b"))
     n:=1024;if os.Getenv("MA3420_RACE")=="1"{n=192}
     for j:=0;j<n;j++{
       size:=128
       if shape=="alternating"&&j%16==0||
          shape=="tiny-first"&&j>=n*3/4||
          shape=="wide-first"&&j<n/4 {size=19<<10}
       data:=genRandomBytes(int64(342000+j),size)
       _,e:=s.PutObject("b",fmt.Sprintf("k/%06d",j),data,"text/plain",nil);mustOK(t,e)
     }
     folder:=filepath.Join(d,segDirName)
     infos,e:=os.ReadDir(folder);mustOK(t,e)
     var live segScan
     var p string
     for _,d:=range infos{
       if _,_,ok:=parseSegName(d.Name());!ok||d.IsDir(){continue}
       at:=filepath.Join(folder,d.Name())
       got,e:=scanSegmentFile(at);mustOK(t,e)
       if !got.sealed&&len(got.entries)>len(live.entries){live,p=got,at}
     }
     if len(live.entries)<n||p==""{t.Fatal("need sufficiently wide native segment")}
     f,e:=os.Stat(p);mustOK(t,e)
     full:=f.Size()
     var scanB []uint64
     for round:=0;round<5;round++{
        runtime.GC()
        var a,b runtime.MemStats
        runtime.ReadMemStats(&a)
        x,e:=scanSegmentFile(p);mustOK(t,e)
        runtime.ReadMemStats(&b)
        if x.valid!=live.valid||!reflect.DeepEqual(x.entries,live.entries){t.Fatal("unstable source segment")}
        scanB=append(scanB,b.TotalAlloc-a.TotalAlloc)
     }
     slices.Sort(scanB)
     t.Logf("MA3420 scan shape=%s rows=%d bytes=%d medianAlloc=%d",shape,len(live.entries),full,scanB[2])
     for _,bound:=range []int{0,1024,4096,16384}{
       alloc:=testing.AllocsPerRun(11,func(){
          out:=ma3420Model(live.entries,full,bound)
          if len(out)!=len(live.entries){panic("lost entry")}
       })
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       out:=ma3420Model(live.entries,full,bound)
       runtime.ReadMemStats(&b)
       if !reflect.DeepEqual(out,live.entries){t.Fatal("prefix reservation changes entries")}
       t.Logf("MA3420 model shape=%s bound=%d rows=%d cap=%d allocs=%g allocB=%d",shape,bound,len(out),cap(out),alloc,b.TotalAlloc-a.TotalAlloc)
     }
  })
 }
 t.Log("MA3420 exact: native segment prefixes and growth forecasts across four physical shapes")
}
