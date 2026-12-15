from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3672/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
assert s.count('var ma3672Mode int\n\n')==1
s=s.replace('var ma3672Mode int\n\n','',1)
for tag in ['ma3672Mode&1!=0 && ','ma3672Mode&2!=0 && ']:
 assert s.count(tag)==1
 s=s.replace(tag,'',1)
assert 'ma3672Mode' not in s
b.write_text(s)
