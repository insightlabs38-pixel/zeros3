from pathlib import Path
import sys
owner,candidate,dest=sys.argv[1:]
s=Path(owner).read_text()
v=Path(candidate).read_text()
a=v.index('func (st *packState) appendLevelLocs(')
b=v.index('// primaries iterates',a)
helper=v[a:b]
assert 'return func(yield' in helper and 'iter.Seq[packLoc]' in helper
assert 'sort' not in helper.lower() or 'slices.SortStableFunc(cold' in helper
a=s.index('func (s *Store) casReadH(')
b=s.index('\n}\n',a)+3
needle='for _, loc := range st.appendLocs(locs[:0], sum) {'
f=s[a:b]
assert f.count(needle)==1
f=f.replace(needle,'for loc := range st.readLocs(locs[:0], sum) {')
s=s[:a]+f+s[b:]
a=s.index('// primaries iterates')
s=s[:a]+helper+s[a:]
# Keep the eager collector byte-for-byte for everyone else.
v=Path(owner).read_text()
def body(x):
    p=x.index('func (st *packState) appendLocs(')
    q=x.index('\n}\n',p)+3
    return x[p:q]
assert body(s)==body(v)
Path(dest).write_text(s)
