from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
chain=('ma3680','ma3702','ma3690','ma3698','ma3706')
with tempfile.TemporaryDirectory() as tmp:
 prev=a
 for i,stage in enumerate(chain):
  out=b if stage==chain[-1] else Path(tmp)/str(i)
  subprocess.run([sys.executable,str(r/stage/'generate.py'),str(prev),str(out)],check=True)
  prev=out
