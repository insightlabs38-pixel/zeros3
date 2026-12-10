from pathlib import Path
from subprocess import run
p=Path(__file__).resolve().parent;r=p.parent
src=p/'src/zeros3.go'
src.write_bytes((r/'recovery-df67/src/zeros3.go').read_bytes())
with (r/'recovery-df67/audit/MA29/patches/fifo-only.patch').open('r') as f:
    run(['patch','--batch','--fuzz=0','-p1','-d',str(src.parent)],stdin=f,check=True)
t=src.read_text()
clean=(r/'ma1130/src/zeros3.go').read_text()
a=clean.index('var repRootChargeSizes')
b=clean.index('func (c *repReadCache) putRoot(',a)
helper=clean[a:b]
assert 'len(d.Refs) <= 512' in helper and 'n/4+256' in helper.replace(' ', '')
i=t.index('func (c *repReadCache) putRoot(')
j=t.index('\n}',i)+2
q=t[i:j]
assert q.count('cost := 6*fileSize + 512')==1
src.write_text(t[:i]+helper+q.replace('cost := 6*fileSize + 512','cost := repCachedRootCharge(r, fileSize)',1)+t[j:])
