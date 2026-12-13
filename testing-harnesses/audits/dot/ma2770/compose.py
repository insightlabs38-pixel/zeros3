"""Compose only reviewed function bodies and leave stamp regeneration to the runner."""
import sys
from pathlib import Path

owner, maintenance, inventory, regroup, refresh, output = [
    Path(p) for p in sys.argv[1:]]
owner, m, i, g, r = [p.read_text() for p in (owner, maintenance, inventory, regroup, refresh)]


def bounds(s, start, end=None):
    a=s.index(start)
    if end:
        b=s.index(end,a)
    else:
        b=s.index("\n}\n",a)+3
    return a,b


for start,end,source in (
    ("func (s *Store) authFiles(",None,i),
    ("func (s *Store) agRegroupLocked(",None,g),
    ("func agScan(", "// agOpenGroup indexes",r),
    ("func (s *Store) agTailLocked(",None,r),
):
    a,b=bounds(owner,start,end)
    c,d=bounds(m,start,end)
    e,f=bounds(source,start,end)
    assert owner[a:b] == m[c:d], f"overlap with selected MA2755 hunks: {start}"
    assert source[e:f] != owner[a:b], f"missing selected patch: {start}"
    m=m[:c]+source[e:f]+m[d:]

Path(output).write_text(m)
