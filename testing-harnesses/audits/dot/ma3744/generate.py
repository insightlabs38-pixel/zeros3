import sys,subprocess
from pathlib import Path
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3722/generate.py'),str(a),str(b)],check=True)
s=b.read_text().replace("!ma3722On","ma3744Mode==0").replace("ma3722On","ma3744Mode!=0")
x='''	q:=make([]repCacheKey,0,live+64)
	for _,k:=range c.order{'''
assert s.count(x)==1
s=s.replace(x,'''	var q []repCacheKey
	if ma3744Mode==2 && cap(c.order)<=4*live+1024 {
		q=c.order[:0]
	}else{
		q=make([]repCacheKey,0,live+64)
	}
	for _,k:=range c.order{''')
x='''	c.order=q
}

func (c *repReadCache) purge()'''
assert s.count(x)==1
s=s.replace(x,'''	if ma3744Mode==2 {clear(c.order[len(q):])}
	c.order=q
}

func (c *repReadCache) purge()''')
b.write_text(s)
