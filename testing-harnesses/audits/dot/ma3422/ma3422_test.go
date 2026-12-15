package main

import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
"time"
 "testing"
)

func TestMA3422SegmentDigestShortlist(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 for _,shape:=range []string{"tiny","alternating","tiny-first","wide-first"}{
  t.Run(shape,func(t *testing.T){
     d:=t.TempDir()
     s,e:=OpenStore(d);mustOK(t,e);defer s.Close()
     mustOK(t,s.CreateBucket("b"))
     n:=1024;if os.Getenv("MA3422_RACE")=="1"{n=192}
     for j:=0;j<n;j++{
       size:=128
       if shape=="alternating"&&j%16==0||
          shape=="tiny-first"&&j>=n*3/4||
          shape=="wide-first"&&j<n/4 {size=19<<10}
       data:=genRandomBytes(int64(342200+j),size)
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
     defer ma3422Narrow.Store(false)
     for round:=0;round<6;round++{
       for _,m:=range []int{round%2,1-round%2}{
          ma3422Narrow.Store(m!=0)
          runtime.GC()
          var a,b runtime.MemStats
          runtime.ReadMemStats(&a)
          var last segScan
          st:=time.Now()
          for k:=0;k<6;k++{
             x,e:=scanSegmentFile(p);mustOK(t,e)
             if x.valid!=live.valid||len(x.entries)!=len(live.entries)||len(x.units)!=len(live.units){t.Fatal("different valid bounds or size")}
             last=x
          }
          ns:=time.Since(st).Nanoseconds()
          runtime.ReadMemStats(&b)
          if !reflect.DeepEqual(last,live){t.Fatal("different valid full scan")}
          t.Logf("MA3422 sample shape=%s rows=%d size=%d round=%d narrow=%d scans=6 ns=%d bytes=%d allocs=%d",shape,len(live.entries),full,round,m,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
       }
     }
     // Duplicate early, with many valid records after it: both scanners
     // must cut at the exact same first repeated digest and trim units.
     b,e:=os.ReadFile(p);mustOK(t,e)
     rh:=packRecHdr(live.v2)
     first:=live.entries[0]
     at:=int64(live.entries[len(live.entries)/3].off)-rh
     orig:=b[int64(first.off)-rh:int64(first.off)+int64(first.stored)]
     fixture:=filepath.Join(t.TempDir(),filepath.Base(p))
     data:=slices.Concat(b[:at],orig,b[at:])
     mustOK(t,os.WriteFile(fixture,data,0600))
     ma3422Narrow.Store(false)
     want,e:=scanSegmentFile(fixture);mustOK(t,e)
     if want.valid!=at||len(want.entries)!=len(live.entries)/3 {t.Fatalf("repeat control did not cut exactly: got=%d want=%d rows=%d",want.valid,at,len(want.entries))}
     ma3422Narrow.Store(true)
     got,e:=scanSegmentFile(fixture);mustOK(t,e)
     if !reflect.DeepEqual(got,want){t.Fatal("repeat changed valid prefix or unit roster")}
  })
 }
 t.Log("MA3422 exact: four genuine segment shapes and first-repeat truncation controls")
}
