#!/usr/bin/env python3
"""Deterministic multiobjective sensitivity over the actual published native 3809 pack panel."""
import sys,re,json,hashlib
from fractions import Fraction as F
from pathlib import Path
p=Path(sys.argv[1]);raw=p.read_bytes(); groups={}
for line in raw.decode().splitlines():
 m=re.search(r'subset=\[([^]]+)\].*arms=(\d+)',line)
 if m: key=m.group(1); groups[key]={'want':int(m.group(2)),'rows':[]};continue
 m=re.search(r'actual lanes=\[([^]]+)\] stored=(\d+) allocated=(\d+) wholeLogical=(\d+) 3selectedLogical=(\d+) pareto=(true|false)',line)
 if m:
  lane,stored,allocated,whole,selected,pareto=m.groups();groups[key]['rows'].append(dict(lanes=lane,stored=int(stored),allocated=int(allocated),whole=int(whole),selected=int(selected),pareto=pareto=='true'))
assert [len(g['rows']) for g in groups.values()]==[54,18]
weights=[F(0),F(1,64),F(1,16),F(1,4),F(1),F(4),F(16),F(64)]
output={}
for key,g in groups.items():
 rows=g['rows'];assert len(rows)==g['want'] and len({r['lanes'] for r in rows})==len(rows)
 fields=('stored','whole','selected')
 for r in rows:
  assert r['pareto']==(not any(all(q[f]<=r[f] for f in fields) and any(q[f]<r[f] for f in fields) for q in rows))
 # Both objective weights are hypothetical conversion factors in charged byte units.
 # A selected unit is the panel's three independent requests per file, not one request.
 winners={};grid=[]
 for a in weights:
  for b in weights:
   def cost(r):return r['stored']+a*r['whole']+b*r['selected']
   w=min(rows,key=lambda r:(cost(r),r['lanes']));assert w['pareto'] or any(q['pareto'] and cost(q)==cost(w) for q in rows))
   winners[w['lanes']]=w;grid.append(dict(wholeWeight=str(a),selected3Weight=str(b),lanes=w['lanes'],score=str(cost(w))))
 # Explicit constrained selection can expose nondominated choices a grid misses.
 baseline=next(r for r in rows if all(x=='raw' for x in r['lanes'].split()))
 constrained=[];cs={}
 for budget in sorted(set(r['stored'] for r in rows)):
  for mult in [F(1),F(5,4),F(3,2),F(2),F(3)]:
   possible=[r for r in rows if r['stored']<=budget and r['whole']<=baseline['whole']*mult]
   if not possible:continue
   w=min(possible,key=lambda r:(r['selected'],r['stored'],r['whole'],r['lanes']));assert w['pareto'];cs[w['lanes']]=w;constrained.append(dict(storedCap=budget,wholeCapMultiple=str(mult),lanes=w['lanes'],selected3Logical=w['selected']))
 output[key]=dict(arms=len(rows),pareto=sum(r['pareto'] for r in rows),raw=baseline,minima={f:min(rows,key=lambda r:(r[f],r['lanes'])) for f in fields},grid=grid,gridWinners=list(winners.values()),constrained=constrained,constrainedWinners=list(cs.values()))
print(json.dumps(dict(panelSHA256=hashlib.sha256(raw).hexdigest(),weightDefinition='whole and three-selected logical-byte conversion weights; not measured prices or access rates',subsets=output),sort_keys=True,separators=(',',':')))
