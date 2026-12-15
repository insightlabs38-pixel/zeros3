from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3940/generate.py',str(a),str(b)],check=True)
s=b.read_text()
x='(ma3858Mode==7||ma3858Mode==8)'
assert s.count(x)==2
s=s.replace(x,'(ma3858Mode==7||ma3858Mode==8||ma3858Mode==9)')
x='var next [4]ma3930Extent'
assert s.count(x)==1
s=s.replace(x,'''if ma3858Mode==9 && cap(data)>128<<10{
    n,small:=0,0
    for _,q:=range c.ma3930Held{
      if q.data!=nil&&q.id!=id&&cap(q.data)<=128<<10{n++;small+=cap(q.data)}
    }
    if n>=2&&small+cap(data)>256<<10{return}
 }
 '''+x)
b.write_text(s)
