from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
original=a.read_text()
x=original.index('func (srv *Server) handleListBuckets(')
y=original.index('\nfunc ',x+6)
v=original[x:y]
assert v.count('\tbuckets := srv.store.ListBuckets()\n')==1
v=v.split('\tbuckets := srv.store.ListBuckets()\n',1)[1].rstrip().removesuffix('}').rstrip()
with tempfile.TemporaryDirectory(dir=b.parent) as d:
 q=Path(d)/'into.go'
 subprocess.run([sys.executable,str(r/'ma3502/generate.py'),str(a),str(q)],check=True)
 subprocess.run([sys.executable,str(r/'ma3506/generate.py'),str(q),str(b)],check=True)
s=b.read_text()
begin=s.index('func (srv *Server) handleListBuckets(');end=s.index('\nfunc ',begin+6)
p='\tbuckets := srv.store.ListBuckets()\n';w=s[begin:end]
assert w.count(p)==1
w=w.replace(p,p+'\tif !ma3508XML.Load() {\n'+v+'\n\t\treturn\n\t}\n',1)
s=s[:begin]+'var ma3508XML, ma3508Unlock atomic.Bool\n\n'+w+s[end:]
p='if len(out) >= bucketRosterDetachMin {'
assert s.count(p)==1
b.write_text(s.replace(p,'if ma3508Unlock.Load() && len(out) >= bucketRosterDetachMin {',1))
