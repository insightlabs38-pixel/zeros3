from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3978.in')
subprocess.run([sys.executable,'ma3940/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3940','MA3978')
c.unlink()
x='[][]int{{0,2,4},{0,2,4,6},{0,4,7,8},{0,2,7,9}}'
assert s.count(x)==1
s=s.replace(x,'[][]int{{0,2,4},{0,2,4,6},{0,4,7,8},{0,2,7,9},{8},{9,0,2,7}}')
x='[]int{0,4,7,8}'
assert s.count(x)==1
s=s.replace(x,'[]int{0,4,7,8,9}')
b.write_text(s)
