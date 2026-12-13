from collections import defaultdict
from pathlib import Path
from statistics import median
import sys,json
d=defaultdict(dict)
a={}
for l in Path(sys.argv[1]).read_text().splitlines():
 if 'LR808 pressure=' in l:
  e=dict(v.split('=',1) for v in l.split('LR808 ',1)[1].split())
  key=(e['pressure'],int(e['pair']))
  assert e['policy'] not in d[key]
  d[key][e['policy']]=e
 elif 'LR808 samples ' in l:
  p=l.split('LR808 samples ',1)[1].split()
  assert len(p)==4
  key=tuple(v.split('=',1)[1] for v in p[:3])
  a[key]=dict((int(k),int(v)) for k,v in (x.split(':') for x in p[3].split(',')))
out={}
assert set(d)=={(m,i) for m in ('quiet','light','burst') for i in range(6)}
expected=None
for mode in ('quiet','light','burst'):
 t=defaultdict(list)
 for i in range(6):
  p=d[mode,i];assert set(p)=={'stock','reserved'}
  x,y=p['stock'],p['reserved']
  e={k:x[k] for k in ('sha256','size')}
  if expected is None:expected=e
  assert e==expected=={k:y[k] for k in e}
  for k in ('wall_ns','cpu_ns'):
   t[k].append(int(y[k])/int(x[k]))
  assert int(x['middle'])==0
  t['graded_windows'].append(int(y['middle']))
  if mode!='quiet':
   u,v=a[mode,'stock',str(i)],a[mode,'reserved',str(i)]
   assert len(u)==int(x['n']) and len(v)==int(y['n'])
   ids=u.keys()&v.keys()
   if len(ids)<48:raise ValueError(('matched overlap too small',mode,i,len(ids)))
   p95=(len(ids)-1)*95//100
   t['matched_n'].append(len(ids))
   t['matched_p95_ns'].append(sorted(v[j] for j in ids)[p95]/sorted(u[j] for j in ids)[p95])
 out[mode]={k:dict(median=median(v),runs=v) for k,v in t.items()}
out['exact']=expected
print(json.dumps(out,indent=2))
