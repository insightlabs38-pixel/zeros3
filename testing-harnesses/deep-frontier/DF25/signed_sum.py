import json, sys, statistics as st
from collections import defaultdict
d = defaultdict(list)
for f in sys.argv[1:]:
    for l in open(f):
        r = json.loads(l)
        if r.get('kind') == 'signed':
            d[(r['family'], r['mode'], r['lane'])].append(r['us'] / 1000)
for k in sorted(d):
    v = sorted(d[k]); p90 = v[min(len(v)-1, int(0.9*len(v)))]
    print(f"{k[0]:10s} {k[1]:8s} {k[2]:12s} n={len(v):2d} median={st.median(v):8.2f} ms  p90={p90:8.2f} ms")
