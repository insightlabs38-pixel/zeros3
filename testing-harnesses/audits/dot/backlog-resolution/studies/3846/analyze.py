#!/usr/bin/env python3
"""Compare actual exact XZ descriptor-reference structural capacities and metadata-input calls."""
import json,sys,hashlib
from pathlib import Path
from fractions import Fraction as F
p1,p2=map(Path,sys.argv[1:]);b1,b2=p1.read_bytes(),p2.read_bytes();groups=json.loads(b1);compact=json.loads(b2);assert len(groups)==24 and len(compact)==8
out=[]
for r in compact:
 g=[x for x in groups if x['name']==r['name']];assert len(g)==3 and sorted(x['page'] for x in g)==[64,256,1024]
 for q in g:assert all(q[k]==r[k] for k in ['members','stock_bytes','stock_calls','stock_structural'])
 assert r['compact_bytes']==r['stock_bytes'] and r['compact_calls']==r['stock_calls']
 lanes=[dict(name='stock',capacity=r['stock_structural'],reads=r['stock_bytes'],calls=r['stock_calls']),dict(name='compact',capacity=r['compact_capacity'],reads=r['compact_bytes'],calls=r['compact_calls'])]
 lanes.extend(dict(name=f"group{x['page']}",capacity=x['group_structural'],reads=x['group_bytes'],calls=x['group_calls']) for x in g)
 budget=[]
 for cap in [1024,4096,16384,32768,65536,131072,262144,524288,1048576]:
  eligible=[x for x in lanes if x['capacity']<=cap];w=min(eligible,key=lambda x:(x['reads'],x['calls'],x['capacity'],x['name'])) if eligible else None
  budget.append(dict(structuralBudget=cap,bestTestedLane=w['name'] if w else None))
 compactlane=lanes[1];bestgroup=min(lanes[2:],key=lambda x:(x['capacity'],x['reads'],x['calls']));saved=compactlane['capacity']-bestgroup['capacity'];extra=bestgroup['reads']-compactlane['reads'];out.append(dict(name=r['name'],members=r['members'],lanes=lanes,budgets=budget,minGroup=bestgroup['name'],groupSavedVsCompact=saved,groupExtraInputVsCompact=extra,extraInputPerCapacitySaved=str(F(extra,saved)) if saved>0 else None))
print(json.dumps(dict(groupSHA256=hashlib.sha256(b1).hexdigest(),compactSHA256=hashlib.sha256(b2).hexdigest(),scope='actual isolated descriptor structural capacities, not peak RSS; hypothetical budget does not reject inputs',cases=out),sort_keys=True,separators=(',',':')))
