from pathlib import Path
import subprocess,sys,tempfile
p,q,trial=map(Path,sys.argv[1:])
old=p.read_text()
with tempfile.TemporaryDirectory(prefix='ma4352-') as d:
    f=Path(d)/'x.go'
    subprocess.run([sys.executable,str(trial),str(p),str(f)],check=True)
    new=f.read_text()
a=old.index('func (srv *Server) handleListObjectsV2(')
b=old.index('// xmlAppendListKey',a)
stock=old[a:b]
i=new.index('\treserveLeft:=');j=new.index('\t\tcreatedAt,',i)
body=new[i:j].replace('urlKeys && ma4336Mode.Load()&8!=0 && size>32<<10','urlKeys && size>32<<10')
x='\tfor _, obj := range page.contents {\n'
k=stock.rindex(x)
assert 'ma4336Mode' not in body and body.count('reserveLeft')==3
q.write_text(old[:a]+stock[:k]+body+stock[k+len(x):]+old[b:])
