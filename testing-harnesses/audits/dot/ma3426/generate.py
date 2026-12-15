from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as td:
 p=Path(td)/'multipart.go'
 subprocess.run([sys.executable,str(r/'ma3392/generate.py'),str(a),str(p)],check=True)
 subprocess.run([sys.executable,str(r/'ma3388/generate.py'),str(p),str(b)],check=True)
