from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    m=Path(d)/'raw.go'
    subprocess.run([sys.executable,str(r/'ma3584/generate.py'),str(a),str(m)],check=True)
    subprocess.run([sys.executable,str(r/'ma3580/generate.py'),str(m),str(b)],check=True)
