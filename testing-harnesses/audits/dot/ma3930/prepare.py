from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
tmp=b.with_suffix('.3930.in')
subprocess.run([sys.executable,'ma3922/prepare.py',str(a),str(tmp)],check=True)
s=tmp.read_text().replace('MA3922','MA3930')
tmp.unlink()
x='[]int{0,3,4,5,6}';assert s.count(x)==1
s=s.replace(x,'[]int{0,3,4,5,6,7}')
x='shared:=cap(ctx.ma3878Data)+cap(ctx.ma3898Data)'
assert s.count(x)==1
s=s.replace(x,x+'\n      for _,row:=range ctx.ma3930Held {shared+=cap(row.data)}')
b.write_text(s)
