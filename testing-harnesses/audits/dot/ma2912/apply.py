from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (x *agLog) apply(')
b=s.index('func (s *Store) agHasGroups()',a)
stop=s.index('// agHasGroups reports',a)
old=s[a:stop].replace('func (x *agLog) apply(', 'func (x *agLog) ma2912LegacyApply(',1)
for line in ['\t\tg.frameBytes += e.loc.n\n','\t\tg.hasTomb = g.hasTomb || e.loc.kind == agTombFrame\n']:
 assert old.count(line)==1
 old=old.replace(line,'',1)
s=s[:stop]+'var ma2912MeasureCounters atomic.Bool\n\n'+old+s[stop:]
a=s.index('func (s *Store) agReloadLocked()')
b=s.index('// agRefresh brings',a)
x=s[a:b]
k='\t\tx.apply(g, fr)'
assert x.count(k)==1
x=x.replace(k,'''		if ma2912MeasureCounters.Load() {
			x.apply(g, fr)
		} else {
			x.ma2912LegacyApply(g, fr)
		}''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
