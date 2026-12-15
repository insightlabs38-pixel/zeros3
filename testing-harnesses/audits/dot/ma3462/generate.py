from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as td:
 p,q=Path(td)/'first.go',Path(td)/'second.go'
 subprocess.run([sys.executable,str(r/'ma3433/generate.py'),str(a),str(p)],check=True)
 subprocess.run([sys.executable,str(r/'ma3443/generate.py'),str(p),str(q)],check=True)
 subprocess.run([sys.executable,str(r/'ma3457/generate.py'),str(q),str(b)],check=True)
