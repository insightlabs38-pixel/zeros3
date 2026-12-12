from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2227/generate.py',str(p)],check=True)
s=p.read_text();needle='ma2227ParsePackBlocks(e.codec,tbl,int(e.stored),e.logical,mode&1!=0)'
assert s.count(needle)==1
p.write_text(s.replace(needle,needle.replace('mode&1','mode&4')))
