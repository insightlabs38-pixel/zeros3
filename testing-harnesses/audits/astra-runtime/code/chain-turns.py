"""Overlay the CO counters and identical workload on CP. All modes use
checked hits. 0 hashes privately, 1 serializes this CPU work, 2 uses CP."""
from pathlib import Path
import sys
d,src=map(Path,sys.argv[1:])
ref=(d/'zeros3.go').read_text()
def edit(a,b,n=1):
    global s
    assert s.count(a)==n,(a,s.count(a))
    s=s.replace(a,b)
s=(src/'zeros3.go').read_text()
a='type packPrefixReader struct {'
edit(a,ref[ref.index('var labMode '):ref.index(a)]+a)
a='lane := labMode.Load() == 2'
i=ref.index(a)
j=ref.index('labHash.Add(hi - lo)',i)+len('labHash.Add(hi - lo)')
counter=ref[i:j].replace(a,'lane := labMode.Load()==1')
assert counter.count('r.hash.Write(b[lo:hi])')==1
edit('r.hashPart(b[lo:hi])',counter.replace('r.hash.Write(b[lo:hi])','r.hashPart(b[lo:hi])'))
edit('r.enterChain()','if labMode.Load()==2 {r.enterChain()}')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
edit("mode == '2' && labPeak.Load() > 1","mode == '1' && labPeak.Load() > 1")
edit('labMode.Store(', 'tr.PrefixJoined.Store(0)\n labMode.Store(')
edit('digest hits=%d','digest joined=%d hits=%d')
edit('", labHits.Load(),','", tr.PrefixJoined.Load(),labHits.Load(),')
(d/'lab.go').write_text(s)
