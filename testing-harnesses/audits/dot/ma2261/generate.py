from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2250/generate.py',str(p)],check=True)
s=p.read_text()
old='const remoteSingletonProofMax = 2 << 20'
assert s.count(old)==1
p.write_text(s.replace(old,'const remoteSingletonProofMax = 4 << 20'))
