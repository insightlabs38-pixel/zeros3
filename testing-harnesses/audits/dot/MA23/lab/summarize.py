from pathlib import Path
from statistics import median
import re,sys
regex = re.compile(r'^(BenchmarkMA23\S+)-\d+\s+\d+\s+([\d.]+) ns/op(.*)')
def arm(tag):
    rows=[]
    for i in range(5):
        text=Path(f'{tag}.{i}.bench').read_text()
        assert '\nPASS\n' in text,tag
        v={}
        for line in text.splitlines():
            m=regex.match(line)
            if not m: continue
            words=m[3].split()
            stats={words[i+1]:float(words[i]) for i in range(0,len(words),2)}
            v[m[1]]=(float(m[2]),stats['B/op'],stats['allocs/op'],stats.get('idle_B',0))
        assert v
        rows.append(v)
    return rows
a,b=map(arm,sys.argv[1:])
names=set(a[0])&set(b[0])
assert names
print('benchmark\tbase_ns\talt_ns\tpaired_median_pct\tpair_min_pct\tpair_max_pct\tbase_B\talt_B\tbase_allocs\talt_allocs\tbase_idle_B\talt_idle_B')
for k in a[0]:
    if k not in names:continue
    x=[i[k] for i in a];y=[i[k] for i in b]
    h=[(q[0]/p[0]-1)*100 for p,q in zip(x,y)]
    xm=list(map(median,zip(*x)));ym=list(map(median,zip(*y)))
    print(k,*[round(z,3) for z in [xm[0],ym[0],median(h),min(h),max(h),xm[1],ym[1],xm[2],ym[2],xm[3],ym[3]]],sep='\t')
