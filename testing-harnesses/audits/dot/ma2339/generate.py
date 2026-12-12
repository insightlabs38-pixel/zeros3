from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2331'/'generate.py'),str(p)],check=True)
s=p.read_text()
old='var ma2331Ordering atomic.Uint32'
assert s.count(old)==1
s=s.replace(old,old+'\nvar ma2339IndexHits atomic.Int64')
old='if ri := c.m[k]; ri != nil {\n\t\tc.recent'
assert s.count(old)==1
s=s.replace(old,'if ri := c.m[k]; ri != nil {\n        ma2339IndexHits.Add(1)\n\t\tc.recent')
p.write_text(s)
