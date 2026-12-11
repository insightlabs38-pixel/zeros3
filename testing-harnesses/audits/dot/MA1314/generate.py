from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1312/src/ma1312_test.go').read_text().replace('ma1312','ma1314').replace('MA1312DurableStreamingFrames','MA1314RealFrameBudget')
a='{"wide", 512, 3, 48 << 10}, {"dense", 96, 22, 48 << 10}, {"narrow", 12, 6, 120}'
assert t.count(a)==1
t=t.replace(a,'{"production",768,46,pruneFrameTargetBytes}')
a='for pair := range 5 {'
assert t.count(a)==1
t=t.replace(a,'for pair:=range 6 {')
a='start := time.Now()'
assert t.count(a)==1
t=t.replace(a,'''var firstHeap uint64
                       calibration:=pair>=4
                       saved:=testHook
                       if calibration {
                         runtime.GC();runtime.GC()
                         runtime.ReadMemStats(&a)
                         testHook=func(where string){
                           if where==hookPruneBeforeFrame && firstHeap==0{
                             runtime.GC();runtime.GC()
                             var m runtime.MemStats
                             runtime.ReadMemStats(&m)
                             firstHeap=m.HeapAlloc
                           }
                         }
                       }
                       start := time.Now()''')
a='elapsed := time.Since(start)'
assert t.count(a)==1
t=t.replace(a,'''elapsed := time.Since(start)
                       testHook=saved
                       if calibration&&firstHeap==0{t.Fatal("missing first durable frame hook")}''')
a='wall=%d alloc=%d mallocs=%d",'
b='wall=%d alloc=%d mallocs=%d calibration=%t heap_delta=%d",'
assert t.count(a)==1
t=t.replace(a,b)
a='b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)'
b='b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, calibration, int64(firstHeap)-int64(a.HeapAlloc))'
assert t.count(a)==1
t=t.replace(a,b)
(p/'src/ma1314_test.go').write_text(t)
