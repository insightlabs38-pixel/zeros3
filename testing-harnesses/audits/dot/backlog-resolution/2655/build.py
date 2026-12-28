from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a));s=s.replace(a,b)
rep('gi         int\n\t// next holds','gi         int\n gWrapped bool // all ghost slots have been replaced since reset\n\t// next holds')
rep('ni   int\n\tgen  uint64 // DF50','ni   int\n nWrapped bool // all scan slots have been replaced since reset\n\tgen  uint64 // DF50')
rep('if old := c.nq[c.ni]; old != (xdScanKey{}) {','if old := c.nq[c.ni]; c.nWrapped && old != (xdScanKey{}) {')
rep('c.nq[c.ni], c.ni = k, (c.ni+1)%len(c.nq)','c.nq[c.ni], c.ni = k, (c.ni+1)%len(c.nq)\n if c.ni==0{c.nWrapped=true}')
rep('c.ghost, c.gi = map[xdProgKey]struct{}{}, 0\n\tclear(c.gq)\n\tc.next, c.ni = map[xdScanKey]int64{}, 0\n\tclear(c.nq)','''// Keys contain only values. Slots from the old epoch are ignored until
 // each has been overwritten; neither FIFO needs a full memory clear.
 c.ghost,c.gi,c.gWrapped=map[xdProgKey]struct{}{},0,false
 c.next,c.ni,c.nWrapped=map[xdScanKey]int64{},0,false''',2)
rep('if old := c.gq[c.gi]; old != (xdProgKey{}) {','if old := c.gq[c.gi]; c.gWrapped && old != (xdProgKey{}) {')
rep('c.gq[c.gi], c.gi = k, (c.gi+1)%len(c.gq)','c.gq[c.gi], c.gi = k, (c.gi+1)%len(c.gq)\n if c.gi==0{c.gWrapped=true}')
p.write_text(s)
