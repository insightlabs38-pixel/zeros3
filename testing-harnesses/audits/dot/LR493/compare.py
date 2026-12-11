"""Compare installed reverse groups to stock order from normalized captures."""
import csv
import sys
from pathlib import Path
from summarize import liveness_page_misses

directory=Path(sys.argv[1])
def load(p):
    with p.open() as f:
        return [tuple(int(r[k]) for k in ('phase','pack_id','off','n')) for r in csv.DictReader(f)]

def counts(rows):
    assert [p for p,*_ in rows]==sorted(p for p,*_ in rows)
    assert set(p for p,*_ in rows)=={1,2,3}
    return tuple(sum(n for p,_,_,n in rows if p==phase) for phase in (1,2,3))

for name in ('small-raw','small-coded','wide-raw','wide-coded'):
    old,new=(load(directory/f'{name}-{m}.csv') for m in (0,1))
    print(name,'observed wrapper bytes',counts(old),'->',counts(new))
    for kb in (256,1024,4096,8192,32768):
        a,b=(liveness_page_misses(rows,kb//4,True) for rows in (old,new))
        print(f'  {kb} KiB modeled cache, liveness page fills: {a} -> {b}')
