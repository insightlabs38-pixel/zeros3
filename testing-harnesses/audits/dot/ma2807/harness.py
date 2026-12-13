from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text().replace("TestMA2777NativeLocatorProbes","TestMA2807BatchScratch").replace("MA2777 shape=","MA2807 shape=")
s=s.replace('all := make([]*locRec, m)','all := make([]*locRec, m)\n\t\tvar memA, memB runtime.MemStats\n\t\truntime.ReadMemStats(&memA)')
s=s.replace('bc, bw := df61CPU()-c, time.Since(t0)','bc, bw := df61CPU()-c, time.Since(t0)\n\t\truntime.ReadMemStats(&memB)')
assert s.count('batch_cpu_ns=%d sha256=%x')==1
s=s.replace('batch_cpu_ns=%d sha256=%x','batch_cpu_ns=%d batch_alloc=%d sha256=%x').replace('bw.Nanoseconds(), bc.Nanoseconds(), h.Sum(nil)','bw.Nanoseconds(), bc.Nanoseconds(), memB.TotalAlloc-memA.TotalAlloc, h.Sum(nil)')
Path(dst).write_text(s)
