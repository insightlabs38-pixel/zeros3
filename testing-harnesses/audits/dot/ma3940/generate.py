from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.test.inc')
s=Path('ma3930/cache.inc').read_text()
x='if cap(q.data)>(256<<10)-bytes{break}'
assert s.count(x)==1
c.write_text(s.replace(x,'if cap(q.data)>(256<<10)-bytes{if ma3858Mode==8{continue};break}'))
try:
 subprocess.run([sys.executable,'ma3930/generate.py',str(a),str(b),str(c)],check=True)
finally:
 c.unlink()
s=b.read_text()
assert s.count('ma3858Mode==7')==2
b.write_text(s.replace('ma3858Mode==7','(ma3858Mode==7||ma3858Mode==8)'))
