from pathlib import Path
import subprocess, sys, tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    mid=Path(d)/'bounded.go'
    subprocess.run([sys.executable,str(r/'ma3552/generate.py'),str(a),str(mid)],check=True)
    subprocess.run([sys.executable,str(r/'ma3536/generate.py'),str(mid),str(b)],check=True)
