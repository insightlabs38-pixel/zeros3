from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3694/generate.py'),str(a),str(b)],check=True)
s=b.read_text().replace('var ma3694BoundStored bool\n\n','').replace('if ma3694BoundStored&&last.kind==zipSegStored','if last.kind==zipSegStored')
assert 'ma3694' not in s
b.write_text(s)
