from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
for n in (1663,1671,1676):
 subprocess.run([sys.executable,f"ma{n}/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (st *packState) readPackedRecord(');b=s.index('// decodePackPayload turns',a)
q=s[a:b]
o='''		*p=slices.Grow((*p)[:0],int(n))[:int(n)]
		buf=*p'''
assert q.count(o)==1
q=q.replace(o,'''		if cap(*p)<int(n){*p=make([]byte,min(64<<10,max(int(n),2*cap(*p))))}
		buf=(*p)[:int(n)]''')
p.write_text(s[:a]+q+s[b:])
