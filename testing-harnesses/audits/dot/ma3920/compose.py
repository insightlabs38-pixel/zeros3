from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(dir=b.parent) as t:
    mid=Path(t)/'rank.go'
    subprocess.run([sys.executable,'ma3894/generate.py',str(a),str(mid),'ma3872/layout.inc'],check=True)
    subprocess.run([sys.executable,'ma3910/generate.py',str(mid),str(b),'ma3892/estimate.inc'],check=True)
