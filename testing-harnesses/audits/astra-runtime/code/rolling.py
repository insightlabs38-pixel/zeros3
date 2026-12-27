"""After competition.py and wave.py on BP. Vary only rolling output vs
the coordinated scheduler vs original allocation in one executable.
Observe actual simultaneous byte ownership, groups and pending turns."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=(p/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
sub('var rollPairs sync.Pool','''var rollPairs sync.Pool
var rollTotal,rollBatches,rollPayload,rollNow,rollHigh atomic.Int64''')
sub('if (compMode=="wave"||compMode=="stage")','if (compMode=="wave"||compMode=="roll"||compMode=="stage")')
sub('if compMode=="wave" {packPrepared.Add(-1)}','if compMode=="wave"||compMode=="roll" {packPrepared.Add(-1)}')
sub('if n > 2*maxPackedChunkBytes && t.startRoll(pr) {','''if compMode=="roll" && n > 2*maxPackedChunkBytes && t.startRoll(pr) {
 rollTotal.Add(1)
 rollPayload.Add(int64(n))
 compMark(&rollNow,&rollHigh,1)
 compMark(&compNow,&compHigh,2*maxPackedChunkBytes)''')
sub('r.ready <- k','rollBatches.Add(1);r.ready <- k')
sub('rollPairs.Put(r.pair)','rollPairs.Put(r.pair);rollNow.Add(-1);compNow.Add(-2*maxPackedChunkBytes)')
sub('var rollPairs sync.Pool',"""var rollPairs sync.Pool
var observeEarly=os.Getenv("PREVIEW_KIB")!=""
var earlyChecked, earlyInflated atomic.Int64""")
sub('if r.decoded += int(l.logical);',"""if observeEarly {
 earlyChecked.Add(int64(l.logical))
 if l.codec!=packCodecRaw{earlyInflated.Add(int64(l.logical))}
 }
 if r.decoded += int(l.logical);""")
(p/'zeros3.go').write_text(s)
s=(p/'lab.go').read_text()
sub('if preview!=0 {t.Fatal("full transfers only")}','')
sub('compMode!="wave"','compMode!="wave" && compMode!="roll"')
sub('if packPrepared.Load()!=0','if rollNow.Load()!=0 || packPrepared.Load()!=0')
sub('before := current()', '''rollHigh.Store(rollNow.Load())
 ck,inf:=earlyChecked.Load(),earlyInflated.Load()
 r0,g0,b0:=rollTotal.Load(),rollBatches.Load(),rollPayload.Load()
 before := current()''')
sub('after := current()', '''after := current()
 fmt.Printf("rolling=%s started=%d groups=%d logicalB=%d high=%d live=%d verified=%d inflated=%d\\n",spec,rollTotal.Load()-r0,rollBatches.Load()-g0,rollPayload.Load()-b0,rollHigh.Load(),rollNow.Load(),earlyChecked.Load()-ck,earlyInflated.Load()-inf)''')
(p/'lab.go').write_text(s)
