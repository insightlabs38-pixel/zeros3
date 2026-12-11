from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma1650/generate.py',str(p)],check=True)
s=p.read_text().replace('var ma1650Trial bool\n\n','').replace('if ma1650Trial && len(sc.entries)==scanBlock{','if len(sc.entries)==scanBlock{')
assert 'ma1650Trial' not in s
p.write_text(s)
