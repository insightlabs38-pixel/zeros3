from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json

arms=['old-a','old-b','sampler','batch','both','hybrid']
runs=defaultdict(dict)
for row in Path(sys.argv[1]).read_text().splitlines():
 if 'MA2732 lane=' not in row:continue
 d=dict(x.split('=',1) for x in row.split('MA2732 ',1)[1].split())
 assert d['lane']=='raw-pricing'
 shape,block=map(int,d['pair'].split('-'))
 key=(shape,int(d['worker']),block)
 assert d['arm'] not in runs[key]
 runs[key][d['arm']]=d
assert set(runs)=={(s,w,b) for s in [0,1] for w in [1,4] for b in range(6)}
out={}
for shape in [0,1]:
 expected=None
 for workers in [1,4]:
  t={}
  rows=[runs[shape,workers,b] for b in range(6)]
  for pair in rows:
   assert set(pair)==set(arms)
   for row in pair.values():
    same={k:row[k] for k in ('selected','output_packs','written','kept','sha256')}
    if expected is None:expected=same
    assert same==expected,(shape,workers,same,expected)
  for arm in arms[1:]:
   t[arm]={}
   for k,gate in [('elapsed_ns',1.08),('cpu_ns',1.05),('allocated',float('inf'))]:
    v=[int(p[arm][k])/int(p['old-a'][k]) for p in rows]
    m=median(v);losses=sum(r>1 for r in v)
    t[arm][k]=dict(ratio=m,slower=losses,fails_gate=bool(m>gate and losses>=5))
  t['exact']=expected
  out[f'{shape}/{workers}']=t
print(json.dumps(out,indent=2,sort_keys=True))
