"""Instrument an AJd overlay for one-factor controls. Keep code layout,
caller, counters and work identical between arms within an experiment.
Never combine unbounded pool capacity with reservation accounting."""
from pathlib import Path
import sys
out,aj,pace=map(Path,sys.argv[1:])
out.mkdir(exist_ok=True)
s=(aj/'zeros3.go').read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
replace('type runPool [3]sync.Pool','''type runPool [3]sync.Pool

var splitMode = os.Getenv("SPLIT")
var splitPool = splitMode=="pool" || splitMode=="quota" || splitMode=="both" || splitMode=="all"
var splitDepth = splitMode=="depth" || splitMode=="both" || splitMode=="all"
var splitQuota = splitMode=="quota" || splitMode=="all"
var splitProbe = os.Getenv("PROBE")!=""
var splitLive, splitHigh, splitTasks, splitPeak, splitMiss, splitWaste, splitDeny atomic.Int64
func splitInUse(now,peak *atomic.Int64,n int64) {
 v:=now.Add(n)
 for h:=peak.Load();v>h;h=peak.Load(){if peak.CompareAndSwap(h,v){break}}
}
''')
replace('switch n {\n\tcase maxPackedChunkBytes + packRecordHeaderSize:', '''if !splitPool {return &p[0]}
 switch n {
 case maxPackedChunkBytes + packRecordHeaderSize:''')
replace('''if bp, _ := pool.class(n).Get().(*[]byte); bp != nil && cap(*bp) == n {
		return (*bp)[:size]
	}
	return make([]byte, size, n)''','''if bp, _ := pool.class(n).Get().(*[]byte); bp != nil && (cap(*bp)==n || !splitPool && cap(*bp)>=size) {
 if splitProbe {
 splitInUse(&splitLive,&splitHigh,int64(cap(*bp)))
 if cap(*bp)>n {splitWaste.Add(int64(cap(*bp)-n))}
 }
 return (*bp)[:size]
 }
 if splitProbe {splitInUse(&splitLive,&splitHigh,int64(n));splitMiss.Add(int64(n))}
 return make([]byte,size,n)''')
replace('pool.class(cap(b)).Put(&b)','if splitProbe {splitLive.Add(-int64(cap(b)))};pool.class(cap(b)).Put(&b)')
replace('&& cap(r.buf) <= runBufClass(len(w.buf), packRunMaxStored)', '&& (!splitPool || cap(r.buf) <= runBufClass(len(w.buf), packRunMaxStored))')
replace('if local {\n\t\tdepth = p.localDepth()', 'if local && splitDepth {\n depth = p.localDepth()')
replace('if local && packed && len(p.queue) != 0 {','if splitQuota && local && packed && len(p.queue) != 0 {')
replace('if !reserveBudget(&authLongHeld, credit, authLongBudget) {','if !reserveBudget(&authLongHeld, credit, authLongBudget) {\n if splitProbe {splitDeny.Add(1)}')
replace('p.inflight += t.bytes','if splitProbe {splitInUse(&splitTasks,&splitPeak,1)};p.inflight += t.bytes')
replace('p.inflight -= t.bytes','if splitProbe {splitTasks.Add(-1)};p.inflight -= t.bytes')
(out/'zeros3.go').write_text(s)
s=pace.read_text()
replace('before := current()', '''live0,tasks0:=splitLive.Load(),splitTasks.Load()
 splitHigh.Store(live0)
 splitPeak.Store(tasks0)
 denied0,waste0,miss0:=splitDeny.Load(),splitWaste.Load(),splitMiss.Load()
 before := current()''')
replace('after := current()', '''after := current()
 if splitProbe {
 fmt.Printf("split=%s live0=%d tasks0=%d live1=%d tasks1=%d highB=%d peakTasks=%d denied=%d excessB=%d newB=%d\\n",splitMode,live0,tasks0,splitLive.Load(),splitTasks.Load(),splitHigh.Load(),splitPeak.Load(),splitDeny.Load()-denied0,splitWaste.Load()-waste0,splitMiss.Load()-miss0)
 }''')
(out/'lab.go').write_text(s)
