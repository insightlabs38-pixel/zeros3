"""Authenticate each abstract component independently; quantify bytes, not timings."""
from pathlib import Path
from collections import defaultdict
import hashlib,json,sys
folder=Path(sys.argv[1]);trace=Path(sys.argv[2])
D=defaultdict(dict)
for x in map(json.loads,trace.read_text().splitlines()):
 assert len(x['leaf'])==1
 D[x['variant']][x['col']]=tuple(x['leaf'][0])
assert len(D)==4 and all(len(m)==128 for m in D.values())

def plan(name,k):
 b=(folder/f'{name}.vortex').read_bytes()
 pieces=[]
 prior=0
 for a,z in sorted(D[name].values()):
  assert 0<=prior<=a<z<=len(b)
  if a>prior:pieces.append((prior,a))
  if k==0:pieces.append((a,z))
  else:pieces.extend((i,min(i+k,z)) for i in range(a,z,k))
  prior=z
 if prior<len(b):pieces.append((prior,len(b)))
 assert len(b)==sum(z-a for a,z in pieces)
 assert all(a[1]==z[0] for a,z in zip(pieces,pieces[1:]))
 assert pieces[0][0]==0 and pieces[-1][1]==len(b)
 bodies=[(hashlib.sha256(b[a:z]).hexdigest(),z-a) for a,z in pieces]
 return dict(size=len(b),chunks=dict(bodies),refs=len(bodies),
   two_probes=sum(z-a for a,z in pieces if a<D[name][65][1] and D[name][65][0]<z))

def cost(x):
 # Estimate a simple pack and two reference lists. Use stock 44 B record
 # headers, plus modeled 36 B per reference. No compression or index included.
 return sum(n+44 for n in x.values())
for k in (0,1024,2048,4096,8192,11264):
 a=plan('base',k)
 for name in ('update-single','update-scattered','append-tail'):
  b=plan(name,k)
  bnew={h:n for h,n in b['chunks'].items() if h not in a['chunks']}
  retained={**a['chunks'],**b['chunks']}
  merged=cost(retained)+36*(a['refs']+b['refs'])
  current=cost(b['chunks'])+36*b['refs']
  print(json.dumps(dict(component_grid=k,edit=name,records=len(retained),refs=a['refs']+b['refs'],
   component_bytes_new=sum(bnew.values()),incremental_packed_model=cost(bnew)+36*b['refs'],
   two_version_packed_model=merged,current_only_packed_model=current,field65_bytes=b['two_probes'])))
