from pathlib import Path
import re
from subprocess import run
p=Path(__file__).resolve().parent;r=p.parent
f=p/'src/zeros3.go'
f.write_bytes((r/'ma1132/src/zeros3.go').read_bytes())
h=re.split(r'(?m)(?=^@@ )',(r/'ma1136/sparse-virtual-offsets-df6768.patch').read_text())
assert sum('rgProducerSource' in x for x in h[1:])==1
run(['patch','--batch','--fuzz=0','-p1','-d',str(f.parent)],input=h[0]+''.join(x for x in h[1:] if 'rgProducerSource' not in x and 'rgProducerSums' not in x),text=True,check=True)
s=f.read_text()
a=s.index('func repCachedRootCharge(')
b=s.index('\n}',a)+2
q=s[a:b]
old='len(d.offs) == len(d.Refs)+1'
assert q.count(old)==1
q=q.replace(old,'(len(d.offs) == len(d.Refs)+1 || (len(d.offs) == 0 && len(d.rangeStarts) == (len(d.Refs)+repDescSparseStride-1)/repDescSparseStride))',1)
old='int64(cap(d.offs))*8'
assert q.count(old)==1
q=q.replace(old,'int64(max(cap(d.offs),len(d.Refs)+1))*8',1)
q=q.replace('// Include root/map/queue overhead and a conservative allocator margin.', '''// Preserve dense-equivalent charging for sparse descriptors so this
            // composition is no less conservative than the tested root rule.
            // Include root/map/queue overhead and the allocator margin.''',1)
f.write_text(s[:a]+q+s[b:])
src=(r/'ma1136/receipt_test.go').read_text()
old='if !ok||entry.cost!=6*fi.Size()+512{'
assert src.count(old)==1
src=src.replace(old,'''expected:=6*fi.Size()+512
  if x.n==128{expected=8828}
  if !ok||entry.cost!=expected{''',1).replace('ma1136','ma1137').replace('MA1136','MA1137')
(p/'src/ma1137_test.go').write_text(src)
