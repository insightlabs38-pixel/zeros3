from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) agRewrite(')
b=s.index('// agRegroupLocked',a)
x=s[a:b]
k='		for _, e := range ents {'
assert x.count(k)==1
v='''		if ma2932SkipNoLive.Load() {
			x.mu.RLock()
			// Maintenance holds the reclaim lease. A sealed victim that is still
			// indexed and has no deciding frames cannot gain fresh frames.
			none := g.sealed && x.groups[g.seq] == g && g.live == 0
			x.mu.RUnlock()
			if none {
				ma2932Skipped.Add(1)
				continue
			}
		}
'''
x=x.replace(k,v+k,1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2932SkipNoLive atomic.Bool\nvar ma2932Skipped atomic.Uint64\n\n'+x+s[b:])
