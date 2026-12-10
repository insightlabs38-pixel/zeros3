from pathlib import Path
from subprocess import run
p=Path(__file__).resolve().parent
r=p.parent
(p/'src'/'zeros3.go').write_bytes((r/'ma1085/src/zeros3.go').read_bytes())
for peer,name in [('ma1093','v2-page-assembly.patch'),('ma1094','bounded-brotli-output.patch')]:
 with (r/peer/name).open() as f:
  run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],stdin=f,text=True,check=True)
