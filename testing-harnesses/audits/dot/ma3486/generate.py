from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(dir=b.parent) as d:
 q=Path(d)/"intermediate.go"
 subprocess.run([sys.executable,str(r/'ma3465/generate.py'),str(a),str(q)],check=True)
 subprocess.run([sys.executable,str(r/'ma3475/generate.py'),str(q),str(b)],check=True)
