"""Compose the qualified DF103 planner and write-side prune transforms."""
from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as d:
    p=Path(d)/"prune.go"
    subprocess.run([sys.executable,str(root/"ma3358/generate.py"),str(a),str(p)],check=True)
    subprocess.run([sys.executable,str(root/"ma3362/generate.py"),str(p),str(b)],check=True)
