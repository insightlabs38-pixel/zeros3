package main

import(
    "bytes"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "testing"
    "time"
)
func TestMA3328ActiveUnitScan(t *testing.T){
    defer ma3328Collect.Store(false)
    useProductionLayout(t)
    df56Writer(t,true)
    dir,_,_,s:=df56Populate(t,306)
    defer s.Close()
    files,e:=os.ReadDir(filepath.Join(dir,segDirName))
    mustOK(t,e)
    checked,probes:=0,int64(0)
    for _,f:=range files{
        if _,_,ok:=parseSegName(f.Name());!ok||f.IsDir(){continue}
        p:=filepath.Join(dir,segDirName,f.Name())
        ma3328Collect.Store(false)
        sc,e:=scanSegmentFile(p)
        mustOK(t,e)
        if sc.sealed||sc.badHdr{continue}
        want,e:=readTxnUnits(p,sc.entries,s.txnKey,s.txnTag)
        mustOK(t,e)
        if len(want)==0{continue}
        checked+=len(want)
        for round:=range 4{
            for arm:=range 3{
                ma3328Collect.Store(arm==1)
                ma3328MagicReads.Store(0)
                var a,b runtime.MemStats
                runtime.GC()
                runtime.ReadMemStats(&a)
                start:=time.Now()
                sc2,e:=scanSegmentFile(p)
                mustOK(t,e)
                got,e:=ma3328ScanUnits(p,sc2,s.txnKey,s.txnTag)
                ns:=time.Since(start).Nanoseconds()
                runtime.ReadMemStats(&b)
                touches:=ma3328MagicReads.Load()
                if !reflect.DeepEqual(sc.entries,sc2.entries)||sc.valid!=sc2.valid||len(got)!=len(want){
                    t.Fatal("scan or unit count differs",arm,len(got),len(want))
                }
                for i,u:=range got{
                    w:=want[i]
                    if u.off!=w.off||u.first!=w.first||u.n!=w.n||!bytes.Equal(u.tail,w.tail)||!bytes.Equal(u.frames,w.frames){
                        t.Fatal("unit ordering or authenticated bytes changed",i)
                    }
                }
                if arm==1 && touches!=0 || arm!=1&&touches<int64(len(want)){t.Fatal("read accounting differs",arm,touches)}
                if arm==0{probes=max(probes,touches)}
                t.Logf("MA3328 sample round=%d arm=%d rows=%d units=%d prefix_reads=%d alloc=%d ns=%d",round,arm,len(sc.entries),len(want),touches,b.TotalAlloc-a.TotalAlloc,ns)
            }
        }
    }
    if checked==0||probes==0{t.Fatal("did not inspect a genuine active segment",checked,probes)}
    t.Logf("MA3328 exact validated units=%d original 4-byte reads max=%d",checked,probes)
}
func TestMA3328NativeRecovery(t *testing.T){
    ma3328Collect.Store(true)
    defer ma3328Collect.Store(false)
    t.Run("disk",TestDF56RedoLostJournal)
    t.Run("peer",TestDF75SharedOpenConfirmsInflightUnit)
    t.Log("MA3328 exact owner redo across suffix losses and shared-reader prefix")
}
