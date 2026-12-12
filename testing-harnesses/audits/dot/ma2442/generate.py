from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) verifyBodiesDeep(')
b=s.index('\n}\n',a)+3
x=s[a:b]
x,n=re.subn(r'\brec\s+\*authRecord\b','size int64',x)
assert n==1
for old,new in [
 ('jobs[i].rec = rec','jobs[i].size = rec.Size'),
 ('if rec := jobs[i].rec; rec != nil {','if size := jobs[i].size; size > 0 {'),
 ('ctx.sizeForProof(rec.Size)','ctx.sizeForProof(size)'),
 ('if rec.Size > authWindowMin {','if size > authWindowMin {'),
]:
    assert x.count(old)==1,old
    x=x.replace(old,new)
p.write_text(s[:a]+x+s[b:])
