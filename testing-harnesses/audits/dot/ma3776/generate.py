import sys,subprocess
from pathlib import Path
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3752/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('func (c *repReadCache) compactRootTickets()')
j=s.index('func (c *repReadCache) purge()',i)
p=s[i:j]
x='''	if len(c.order)<=2*live+256 {return}
	q:=make([]repCacheKey,0,live+64)'''
assert p.count(x)==1
p=p.replace(x,'''	shrink:=cap(c.order)>4*live+1024
	if len(c.order)<=2*live+256&&!shrink{return}
	q:=c.order[:0]
	if shrink{q=make([]repCacheKey,0,live+64)}''')
x='''	c.order=q'''
assert p.count(x)==1
p=p.replace(x,'''	if !shrink{clear(c.order[len(q):])}
	c.order=q''')
b.write_text(s[:i]+p+s[j:])
