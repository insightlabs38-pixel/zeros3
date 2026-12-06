from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (c *rgPlanCache) scan(');b=s.index('// room charges',a)
f=s[a:b]
assert 'c.scanned, c.old, c.total = true, nil, 0' in f
f=f.replace('c.scanned, c.old, c.total = true, nil, 0','''	previous:=c.old
	c.scanned, c.old, c.total = true, previous[:0], 0
	defer func(){
		// Do not retain stale filenames when a later scan shrinks.
		if len(c.old)<len(previous){clear(previous[len(c.old):])}
		if cap(c.old)>2*len(c.old)+1024{c.old=slices.Clone(c.old)}
	}()''',1)
s=s[:a]+f+s[b:];p.write_text(s)
