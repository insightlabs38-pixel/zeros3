import json, sys, statistics as st, collections
rows=[json.loads(l) for l in open(sys.argv[1]) if '"q"' in l]
skip0 = True
g=collections.defaultdict(list)
for r in rows:
    if skip0 and r['round']==0: continue
    g[(r['reader'],r['q'],r['arm'])].append(r)
arms=sorted({k[2] for k in g}, key=lambda a: ['pin','pinB','cand','cand-off'].index(a) if a in ['pin','pinB','cand','cand-off'] else 9)
print(f"{'reader':14s} {'q':6s} " + " ".join(f"{a+' cpu ms':>12s} {a+' rchar MB':>12s} {a+' wall ms':>11s}" for a in arms))
for (reader,q) in sorted({(k[0],k[1]) for k in g}):
    cells=[]
    for a in arms:
        L=g[(reader,q,a)]
        cells.append(f"{1000*st.median(x['server_cpu_s'] for x in L):12.1f} {st.median(x['rchar'] for x in L)/1e6:12.2f} {1000*st.median(x['wall_s'] for x in L):11.1f}")
    print(f"{reader:14s} {q:6s} " + " ".join(cells))
