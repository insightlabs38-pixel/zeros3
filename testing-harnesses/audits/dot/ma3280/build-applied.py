from pathlib import Path
import sys

src,dst=map(Path,sys.argv[1:])
s=src.read_text().replace("TestMA3274AppliedPieceSharing","TestMA3280AppliedPieceSharing").replace("MA3274 exact applied","MA3280 exact applied")
s=s.replace('"reflect"', '"reflect"\n"runtime"')
s=s.replace("for arm := range 3 {", "for _, arm := range []int{0, 1, 2, 3, 2, 0, 1, 3} {")
s=s.replace("ma3270Share.Store(arm == 1)", "ma3270Share.Store(arm == 1 || arm == 2)\nma3280Lazy.Store(arm == 2)")
s=s.replace("defer ma3270Share.Store(false)", "defer ma3270Share.Store(false)\ndefer ma3280Lazy.Store(false)")
s=s.replace("start := time.Now()", """runtime.GC()
                            var before,after runtime.MemStats
                            runtime.ReadMemStats(&before)
                            start := time.Now()""")
s=s.replace("elapsed := time.Since(start)", "elapsed := time.Since(start)\nruntime.ReadMemStats(&after)")
s=s.replace("elapsed_ns=%d\"", "elapsed_ns=%d alloc=%d mallocs=%d\"")
s=s.replace("elapsed.Nanoseconds())","elapsed.Nanoseconds(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)")
dst.write_text(s)
