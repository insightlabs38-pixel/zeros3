from pathlib import Path
from subprocess import run
import re
p=Path(__file__).resolve().parent
r=p.parent
(p/'src'/'zeros3.go').write_bytes((r/'ma1095/src/zeros3.go').read_bytes())
h=re.split(r'(?m)(?=^@@ )',(r/'ma1103/compact-cache-after-ma1085.patch').read_text())
assert 'rgProducerSource' in h[1] and len(h)>4
patch=h[0]+''.join(h[2:])
run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=patch,text=True,check=True)
