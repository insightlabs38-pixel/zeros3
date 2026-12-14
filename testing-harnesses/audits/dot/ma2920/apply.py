from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agCompact(')
b=s.index('// agRewrite copies',a)
x=s[a:b]
k='\tvar victims []*agGroup'
assert x.count(k)==1
x=x.replace(k,'''	var victims []*agGroup
	mode:=ma2920Mode.Load()
	nextPending:=make(map[uint64]ma2920Deferral)
	now:=ma2920Clock.Load()''',1)
k='\t\t\tvictims = append(victims, g)'
assert x.count(k)==1
x=x.replace(k,'''			if mode>0 && !g.hasTomb && g.live>=0 && g.frameBytes>g.live && g.frameBytes-g.live < 32<<10 {
				if mode==1{continue}
				pre:=ma2920Pending[q]
				if pre.g!=g{pre=ma2920Deferral{g,now}}
				if now-pre.seen<2 {
					nextPending[q]=pre
					continue
				}
				ma2920Expired.Add(1)
			}
'''+k,1)
k='\tx.mu.RUnlock()\n\tif len(victims) > 0'
assert x.count(k)==1
x=x.replace(k,'\tx.mu.RUnlock()\n\tma2920Pending=nextPending\n\tif len(victims) > 0',1)
head='''var ma2920Mode, ma2920Clock, ma2920Expired atomic.Int64
type ma2920Deferral struct { g *agGroup; seen int64 }

// Test process exercises one maintained store at a time. All reads and writes
// from compaction occur under that Store's publication mutex.
var ma2920Pending map[uint64]ma2920Deferral

'''
Path(sys.argv[2]).write_text(s[:a]+head+x+s[b:])
