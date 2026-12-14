from pathlib import Path
import sys
s = Path(sys.argv[1]).read_text()
a = s.index('func (s *Store) agRewrite(')
b = s.index('// agRegroupLocked',a)
x = s[a:b]
k = '\tfor _, g := range victims {\n\t\tx.mu.RLock()'
assert x.count(k)==1
x=x.replace(k,'\tlazyHistory := ma2905LazyHistory.Load()\n'+k,1)
old='\t\t\toutside := slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })'
new='''			var outside bool
			if !lazyHistory || (w == e.loc && e.loc.kind == agTombFrame) {
				outside = slices.ContainsFunc(x.older[e.sha], func(q uint64) bool { return !in[q] })
			}'''
assert x.count(old)==1
x=x.replace(old,new,1)
Path(sys.argv[2]).write_text(s[:a]+'var ma2905LazyHistory atomic.Bool\n\n'+x+s[b:])
