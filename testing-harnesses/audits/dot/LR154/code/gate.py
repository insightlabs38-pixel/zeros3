import csv,statistics,sys
from collections import defaultdict

groups=defaultdict(list)
identity=defaultdict(set)
for r in csv.DictReader(open(sys.argv[1])):
    identity[r['shape'],r['cap_kib'],r['expired']].add((r['visits'],r['raw']))
    if r['cap_kib']=='256':
        groups[r['shape'],r['policy']].append(tuple(int(r[k]) for k in ('expired','opens','bytes','files','switches')))
assert len(identity)==393
assert all(len(v)==1 for v in identity.values())
shapes=('prefix-window','oscillating-families','narrow-tail')
for s in shapes:
    for (u,p),x in groups.items():
        if s==u:
            print(s,p,x[0],x[-1])
for p in ('walk','shared','soft-birth','soft-coordinate','fit-guard'):
    checks=[]
    for s in shapes:
        a,b=groups[s,'hash'],groups[s,p]
        checks.append((b[0][1]/a[0][1]-1,b[0][2]/a[0][2]-1,1-b[-1][2]/a[-1][2]))
    passed=max(x[0] for x in checks)<=.10 and max(x[1] for x in checks)<=.01 and statistics.median(x[2] for x in checks)>=.10
    print(p,checks,statistics.median(x[2] for x in checks),passed)
