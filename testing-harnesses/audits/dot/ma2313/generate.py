from pathlib import Path
import sys
import subprocess
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2303'/'generate.py'),str(p)],check=True)
s=p.read_text().replace('var ma2303Batched atomic.Bool\n','').replace('if ma2303Batched.Load() && len(b.entries)>=256 {','if len(b.entries)>=1024 {')
assert 'ma2303' not in s
p.write_text(s)
