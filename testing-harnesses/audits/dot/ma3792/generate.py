from pathlib import Path
import tempfile,subprocess,sys
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
 p=Path(d)/'orphan.go'
 subprocess.run([sys.executable,str(r/'ma3770/generate.py'),str(a),str(p)],check=True)
 subprocess.run([sys.executable,str(r/'ma3706/generate.py'),str(p),str(b)],check=True)
