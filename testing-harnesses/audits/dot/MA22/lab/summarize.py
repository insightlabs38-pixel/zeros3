from pathlib import Path
from statistics import median
import re,sys
regex = re.compile(r'^(BenchmarkMA22\S+)-\d+\s+\d+\s+([\d.]+) ns/op(?:\s+[\d.]+ MB/s)?\s+(\d+) B/op\s+(\d+) allocs/op')
base, alt = sys.argv[1:]
def arm(tag):
    rows=[]
    for i in range(5):
        s=Path(f'{tag}.{i}.bench').read_text()
        assert '\nPASS\n' in s, tag
        v={m[1]:tuple(map(float,m.groups()[1:])) for m in map(regex.match,s.splitlines()) if m}
        assert v
        rows.append(v)
    return rows
a,b=arm(base),arm(alt)
print('benchmark\tbase_ns\talt_ns\tpaired_median_pct\tpair_min_pct\tpair_max_pct\tbase_B\talt_B\tbase_allocs\talt_allocs')
assert set(a[0]) & set(b[0]), (base, alt)
for k in [name for name in a[0] if name in b[0]]:
    x=[i[k] for i in a]; y=[i[k] for i in b]
    h=[(q[0]/p[0]-1)*100 for p,q in zip(x,y)]
    xm=list(map(median,zip(*x))); ym=list(map(median,zip(*y)))
    print(k,*[round(z,3) for z in [xm[0],ym[0],median(h),min(h),max(h),xm[1],ym[1],xm[2],ym[2]]],sep='\t')
