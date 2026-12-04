import csv
import sys
from collections import defaultdict
from statistics import median
from pathlib import Path

p = Path(sys.argv[1] if len(sys.argv) > 1 else 'holdout.log')
data = p.read_text().splitlines()
assert any(x.endswith('PASS') for x in data) and not any(x.startswith('--- FAIL:') for x in data)
rows = defaultdict(dict)
names = tuple(dict.fromkeys(x.split(',')[2] for x in data if x.startswith('LR11,')))
assert len(names) == 3
labels = dict(zip(names, ['go-1', 'kube-1', 'python-1']))
for line in csv.reader(x for x in data if x.startswith('LR11,')):
    _, lane, key, shape, rep, mode, ops, cap, gets, size, ev, waits, pro, prob, p95, hot = line
    cfg = labels[key], lane, shape == 'true', int(cap)
    idx = int(mode), int(rep)
    assert idx not in rows[cfg]
    get, size = int(gets), int(size)
    rows[cfg][idx] = (int(ops), get, size, get * .9e-3 + size / (96 << 20), int(p95), int(hot), int(waits), int(ev))

out = csv.writer(sys.stdout, delimiter='\t', lineterminator='\n')
out.writerow('family lane shape cap mode reps ops gets bytes work_ms p95_ns hot_p95_ns wait evict gets_pct bytes_pct work_pct p95_pct hot_pct' .split())
assert len(rows) == 27
for (family,lane,shape,cap), arms in rows.items():
    reps = 2 if shape or cap == 512 << 10 else 3
    assert set(arms) == {(m,r) for m in range(4) for r in range(reps)}
    assert len({a[0] for a in arms.values()}) == 1
    med = [tuple(median(v) for v in zip(*(arms[m,r] for r in range(reps)))) for m in range(4)]
    for m, (ops,g,b,w,p,h,wait,ev) in enumerate(med):
        ratio = [round(100*(y/x-1),2) if x else 'NA' for x,y in zip(med[0][1:6], med[m][1:6])]
        out.writerow([family,lane,int(shape),cap,m,reps,ops,g,b,round(w*1000,3),p,h,wait,ev,*ratio])
