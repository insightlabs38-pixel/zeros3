package main

import (
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "runtime/pprof"
 "testing"
 "time"
)

type ma3407Layout struct{open,sealed,rows,units int;bytes int64}
func ma3407MeasureLayout(t *testing.T,d string)ma3407Layout{
 t.Helper()
 dir:=filepath.Join(d,segDirName)
 entries,e:=os.ReadDir(dir);mustOK(t,e)
 var out ma3407Layout
 for _,entry:=range entries{
    if _,_,ok:=parseSegName(entry.Name());!ok||entry.IsDir(){continue}
    p:=filepath.Join(dir,entry.Name())
    sc,e:=scanSegmentFile(p);mustOK(t,e)
    if sc.badHdr{t.Fatal("bad layout fixture")}
    f,e:=os.Stat(p);mustOK(t,e)
    if sc.sealed{out.sealed++}else{out.open++}
    out.rows+=len(sc.entries);out.units+=len(sc.units);out.bytes+=f.Size()
 }
 return out
}
func TestMA3407MatchedLayoutReplay(t *testing.T){
 useProductionLayout(t);df56Writer(t,true)
 profdir:=os.Getenv("MA3407_PROFILES")
 if profdir==""{t.Fatal("missing profile workspace")}
 old:=segTargetBytes;segTargetBytes=64<<20;defer func(){segTargetBytes=old}()
 root:=t.TempDir()
 seed:=filepath.Join(root,"seed")
 s,e:=OpenStore(seed);mustOK(t,e)
 mustOK(t,s.CreateBucket("b"))
 const n=768
 for j:=0;j<10;j++{for i:=0;i<n;i++{
    _,e:=s.PutObject("b",fmt.Sprintf("k/%05d",i),[]byte(fmt.Sprintf("p/%05d/%05d",j,i)),"text/plain",nil);mustOK(t,e)
 }}
 mustOK(t,s.nsConsolidate(true))
 base,_:=df104Published(s)
 mustOK(t,s.Close())
 dirs:=map[string]string{}
 layouts:=map[string]ma3407Layout{}
 for _,shape:=range []string{"dense","sparse"}{
    dir:=filepath.Join(root,shape)
    mustOK(t,os.CopyFS(dir,os.DirFS(seed)))
    own,e:=OpenStore(dir);mustOK(t,e)
    if off,_:=df104Published(own);off!=base{t.Fatalf("common base did not reopen: %d",off)}
    for i:=0;i<n;i++{
      k:=i
      if shape=="sparse"{k=i%96}
      _,e:=own.PutObject("b",fmt.Sprintf("k/%05d",k),[]byte(fmt.Sprintf("s/%05d/%05d",0,i)),"text/plain",nil);mustOK(t,e)
    }
    end:=own.journal.end.Load()
    expected:=nsDump(t,own)
    mustOK(t,own.Close())
    r,e:=OpenStoreShared(dir);mustOK(t,e)
    if got:=nsDump(t,r);got!=expected{t.Fatal("exact shared control differs")}
    mustOK(t,r.Close())
    layouts[shape]=ma3407MeasureLayout(t,dir)
    t.Logf("MA3407 layout %s prefix=%d suffix=%d segments=%+v",shape,base,end-base,layouts[shape])
    dirs[shape]=dir
 }
 x,y:=layouts["dense"],layouts["sparse"]
 if x.open<1||x.open!=y.open||x.sealed!=y.sealed||x.units!=y.units||x.rows!=y.rows{t.Fatalf("physical control differs: %+v vs %+v",x,y)}
 for sample,shape:=range []string{"dense","sparse","sparse","dense"}{
    path:=filepath.Join(profdir,fmt.Sprintf("%d-%s.pprof",sample,shape))
    output,e:=os.Create(path);mustOK(t,e)
    runtime.GC()
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    mustOK(t,pprof.StartCPUProfile(output))
    start:=time.Now()
    var opens int
    for time.Since(start)<1600*time.Millisecond {
       r,e:=OpenStoreShared(dirs[shape]);mustOK(t,e)
       if off,_:=df104Published(r);off!=base{t.Fatal("base changed during sampling")}
       mustOK(t,r.Close())
       opens++
    }
    elapsed:=time.Since(start)
    runtime.ReadMemStats(&after)
    pprof.StopCPUProfile();mustOK(t,output.Close())
    if opens<8{t.Fatalf("inadequate open samples: %d",opens)}
    t.Logf("MA3407 exact sample=%d lane=%s opens=%d ns=%d allocated=%d",sample,shape,opens,elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc)
 }
}
