"""Compose exact source transforms, not old revision producer stamps."""
from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as t:
    p=Path(t)/"streamed.go"
    subprocess.run([sys.executable,str(root/"ma3322/generate.py"),str(a),str(p)],check=True)
    subprocess.run([sys.executable,str(root/"ma3321/generate.py"),str(p),str(b)],check=True)
