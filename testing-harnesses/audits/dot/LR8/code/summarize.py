import csv
import sys
from collections import defaultdict

b=defaultdict(list)
with open(sys.argv[1]) as f:
    for r in csv.DictReader(l.removeprefix('HISTORY,') for l in f if l.startswith('HISTORY,')):
        b[r['family']].append(r)
assert len(b)==7 and all(len(v)==6 for v in b.values()), 'incomplete frozen histories'
def v(r,key):return int(r[key])
def diff(a,b): return 100*(a/b-1)

print("family\tlayout\tfixed\tdeltaPhysical_pct\tcoldP95_deltaStock_pct\tcoldP95_deltaBestFixed_pct")
score={}
for name, rows in b.items():
    native=next(x for x in rows if x['layout']=='fixed1024')
    n95=v(native,'coldP95')
    feasible=[x for x in rows if x['layout'].startswith('fixed') and 10*v(x,'coldP95')<=11*n95]
    fixed=min(feasible,key=lambda x:v(x,'physical'))
    for x in rows:
        if x['layout'].startswith('fixed'):
            continue
        p=diff(v(x,'physical'),v(fixed,'physical'))
        q=diff(v(x,'coldP95'),n95)
        a=diff(v(x,'coldP95'),v(fixed,'coldP95'))
        print(name,x['layout'],fixed['layout'],f'{p:+.2f}',f'{q:+.2f}',f'{a:+.2f}',sep='\t')
        if name in ('go','python','kube'):
            score.setdefault(x['layout'],[]).append((p,q))
for lane, pairs in score.items():
    qualifies=sum(p<=-8 for p,q in pairs)>=2 and all(p<=2 and q<=10 for p,q in pairs)
    print("GATE",lane,"PASS" if qualifies else "FAIL",sep='\t')
