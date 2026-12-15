from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3384/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='var ma3384Owned atomic.Bool\n\n'
assert s.count(p)==1 and s.count('ma3384Owned.Load()')==1
s=s.replace(p,'').replace('ma3384Owned.Load()','true')
assert 'ma3384' not in s
b.write_text(s)
