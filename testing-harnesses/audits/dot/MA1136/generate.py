from pathlib import Path
import re
p=Path(__file__).resolve().parent
s=(p.parent/'ma1134/src/zeros3.go').read_text()
s,n=re.subn(r'(?m)^\s*ma1134Stride\s+int\n','\n',s,count=1)
assert n==1
s,n=re.subn(r'(?m)^\s*d\.ma1134Stride\s*=\s*stride\n','\n',s,count=1)
assert n==1
assert s.count('stride := int(ma1134Mode.Load())')==1
s=s.replace('stride := int(ma1134Mode.Load())','stride := repDescSparseStride',1)
assert s.count('if stride > 1 && len(d.Refs) >= 64 {')==1
s=s.replace('if stride > 1 && len(d.Refs) >= 64 {','if len(d.Refs) >= 128 {',1)
for a,b in [('ma1134Points','rangeStarts'),('d.ma1134Stride','repDescSparseStride'),('ma1134Seek','seekOffset')]:
 s=s.replace(a,b)
a=s.index('// repDesc maps a virtual logical component')
s=s[:a]+'''// Large descriptors retain one checked point per band in place of
// one point per ref. Reads scan at most one band after the point search.
const repDescSparseStride = 32

'''+s[a:]
assert 'ma1134' not in s
(p/'src/zeros3.go').write_text(s)
