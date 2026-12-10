from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent
r=p.parent
f=p/'src/zeros3.go'
f.write_bytes((r/'ma1117/src/zeros3.go').read_bytes())
for name in ('ma1112/sst-typed-serving-cache.patch','ma1120/sst-compact-after-ma1112.patch'):
    hunks=re.split(r'(?m)(?=^@@ )',(r/name).read_text())
    stamp=[h for h in hunks[1:] if 'rgProducerSource' in h]
    assert len(stamp)==1, (name,len(stamp))
    body=[h for h in hunks[1:] if h not in stamp]
    run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=hunks[0]+''.join(body),text=True,check=True)
s=f.read_text()
a=s.index('func repCachedObjectCharge(')
b=s.index('\n}',a)+2
t=s[a:b]
assert t.count('rep.Kind != repKindParquet ||')==1
t=t.replace('rep.Kind != repKindParquet ||','(rep.Kind != repKindParquet && rep.Kind != repKindSST) ||',1)
s=s[:a]+t+s[b:]
s=s.replace('// A large Parquet wrapper mostly holds an opaque recipe byte array.','// A large structured wrapper mostly holds an opaque recipe byte array.',1)
f.write_text(s)
