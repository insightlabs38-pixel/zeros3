from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (d *authDeltaBody) dict('); b=s.index('func (d *authDeltaBody) ReadAt(',a)
r=s[a:b]
q='if len(segs)==1{'
assert r.count(q)==1
r=r.replace(q,'if ma2072Mode.Load() && len(segs)==1{',1)
q='d.dictionaryDone(int64(len(view)))'
assert r.count(q)==1
r=r.replace(q,'ma2072Borrow.Add(1)\n        '+q)
q='func (d *authDeltaBody) dictionaryDone(n int64){'
assert r.count(q)==1
r=r.replace(q,q+'\n ma2072Reads.Add(1)')
p.write_text(s[:a]+'var ma2072Mode atomic.Bool\nvar ma2072Borrow,ma2072Reads atomic.Int64\n\n'+r+s[b:])
