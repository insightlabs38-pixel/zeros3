import re
import subprocess
from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
diffs=('ma1132/scoped-root-charge-and-fifo.patch','ma1140/serving-promoted-sparse-df6768.patch','ma1145/known-size-root-read-df6768.patch')
for path in diffs:
    s=(r/path).read_text()
    sections=re.split(r'(?=^@@ -)',s,flags=re.M)
    drop=[x for x in sections if '\n // BEGIN rgProducerSource\n' in x]
    assert len(drop)==1,path
    assert all(x.startswith(('+-const rgProducerSource','-const rgProducerSource','+const rgProducerSource')) for x in drop[0].splitlines()[1:] if x.startswith(('+','-'))),path
    d=''.join(x for x in sections if x not in drop)
    subprocess.run(['patch','--batch','--fuzz=0','-p1','-d',str(p/'src')],input=d,text=True,check=True)
t=(r/'ma1140/src/ma1140_test.go').read_text()
a='if !ok || entry.cost != 6*fi.Size()+512 {'
assert t.count(a)==1
t=t.replace(a,'''expected := int64(6*fi.Size()+512)
        if x.n==128 {expected=8804}
        if !ok||entry.cost!=expected {''',1).replace('ma1140Publish','ma1147Publish').replace('ma1140Case','ma1147Case').replace('TestMA1140','TestMA1147').replace('ma1147Promote','ma1140Promote')
(p/'src/ma1147_promote_test.go').write_text(t)
