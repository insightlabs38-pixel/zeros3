from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA685','MA686').replace('CompleteWarmOptimizerBreakdown','ReportHeapBoundary')
s=s.replace('"sync"','"runtime"')
a=s.index('\ttype record struct')
b=s.index('\t\tcheck, e :=',a)
s=s[:a]+''' mode:=os.Getenv("MA686_MODE")
 defer func(){testOptSample686=nil}()
 for rep:=range 4{
    var gc,stats time.Duration
    var heap,pause uint64
    var before,after runtime.MemStats
    runtime.ReadMemStats(&before)
    testOptSample686=func(g *rgGraph,ms *runtime.MemStats){
       start:=time.Now()
       if mode!="no-force"{runtime.GC()}
       gc=time.Since(start)
       start=time.Now()
       runtime.ReadMemStats(ms)
       stats=time.Since(start)
       if mode=="hold-graph"{runtime.KeepAlive(g)}
       heap=ms.HeapAlloc;pause=ms.PauseTotalNs-before.PauseTotalNs
    }
    start:=time.Now()
    got,e:=l.s.AuthorityOptimize(t.Context(),p)
    wall:=time.Since(start)
    testOptSample686=nil
    mustOK(t,e)
    runtime.ReadMemStats(&after)
    if got.Reuse==nil||got.Reuse.OptionMisses!=0||got.Reuse.Written!=0{t.Fatalf("not a warmed native pass %+v",got.Reuse)}
'''+s[b:]
a=s.index('\t\tget, scan, finish')
s=s[:a]+'''    t.Logf("MA686 mode=%s rep=%d keys=%d elapsed_ns=%d force_ns=%d stats_ns=%d heap=%d reported_mib=%d total_alloc=%d collections=%d pause_ns=%d exact=true",mode,rep,len(last),wall.Nanoseconds(),gc.Nanoseconds(),stats.Nanoseconds(),heap,got.HeapMiB,after.TotalAlloc-before.TotalAlloc,after.NumGC-before.NumGC,pause)
 }
}
'''
Path(argv[2]).write_text(s)
