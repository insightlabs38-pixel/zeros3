import re
import subprocess
from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
b=r/'df6566/pristine/zeros3.go'
v=r/'ma1125/src/zeros3.go'
q=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(b),str(v)],text=True,capture_output=True)
if q.returncode!=1:raise RuntimeError(q.stderr)
patches=(q.stdout,(r/'ma1150/sst-serving-trailer-compaction-after-ma1125.patch').read_text())
for patch in patches:
    hunks=re.split(r'(?m)(?=^@@ )',patch)
    kept=[hunks[0]]
    for h in hunks[1:]:
        if re.search(r'(?m)^ // BEGIN rgProducer(?:Source|Sums)$',h):
            for line in h.splitlines()[1:]:
                if line.startswith(('+','-')):
                    assert re.match(r'''^[+-](?:const rgProducerSource = "[0-9a-f]+"|\s*'[A-Z]':\s*"[0-9a-f]+",?\s*)$''',line),line
        else:
            kept.append(h)
    edit=''.join(kept)
    subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=edit,text=True,check=True)
