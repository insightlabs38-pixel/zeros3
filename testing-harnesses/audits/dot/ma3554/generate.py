from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(dir=b.parent) as d:
 q=Path(d)/'age.go'
 subprocess.run([sys.executable,str(r/'ma3550/generate.py'),str(a),str(q)],check=True)
 subprocess.run([sys.executable,str(r/'ma3528/generate.py'),str(q),str(b)],check=True)
s=b.read_text()
p='prioritize:=ma3550Age.Load() && limit>0 && len(s.uploads)<=4096'
q='return eligible[:limit]'
assert s.count(p)==s.count(q)==1
s=s.replace(p,'prioritize:=ma3550Age.Load() && limit==maxMultipartExpiryPerPass && len(s.uploads)<=4096')
s=s.replace(q,'clear(eligible[limit:])\n\t\treturn eligible[:limit:limit]')
b.write_text(s)
