from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(root/"ma3248/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
for old,new in (("var ma3248Run atomic.Bool\n\n",""),("if ma3248Run.Load() && len(uploads)>1","if len(uploads)>1")):
    assert s.count(old)==1,old
    s=s.replace(old,new)
assert "ma3248" not in s
b.write_text(s)
