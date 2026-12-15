from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
    prev=a
    for n,k in enumerate(('ma3620','ma3644','ma3646','ma3628','ma3648')):
        dest=b if n==4 else Path(d)/str(n)
        subprocess.run([sys.executable,str(r/k/'generate.py'),str(prev),str(dest)],check=True)
        prev=dest
