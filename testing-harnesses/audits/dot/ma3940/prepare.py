from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3940.in')
subprocess.run([sys.executable,'ma3930/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3930','MA3940')
c.unlink()
x='var ws [6]witness'
assert s.count(x)==1
s=s.replace(x,'var ws [10]witness')
x='blocks:=repTestBlocks(24,26<<10,3914+int64(i/2))'
assert s.count(x)==1
s=s.replace(x,'''size:=[10]int{26,26,26,26,26,26,84,124,176,210}[i]
  blocks:=repTestBlocks(18,size<<10,3914+int64(i/2))''')
x='[][]int{{0,1},{0,2},{0,2,4}}'
assert s.count(x)==1
s=s.replace(x,'[][]int{{0,2,4},{0,2,4,6},{0,4,7,8},{0,2,7,9}}')
x='at:=2048+(i%4)*128+frame*113'
assert s.count(x)==1
s=s.replace(x,x+'\n        if offset==3 && j==0 && frame%2==1 {at+=80<<10}')
s=s.replace('[]int{0,3,4,5,6,7}','[]int{0,4,7,8}')
b.write_text(s)
