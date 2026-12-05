"""Normalize matched native read/real allocation receipts; never invent data."""
import collections,csv,re,statistics,sys
from pathlib import Path
mode=sys.argv[1]
stores={}; query=collections.defaultdict(dict); policies={}
for path in map(Path,sys.argv[2:]):
 t=path.read_text()
 if not re.search(r'^PASS$',t,re.M): raise ValueError(f'{path} missing successful close')
 for line in t.splitlines():
  m=re.search(r'LR30(STORE|TOUCH|POLICY) (.*)',line)
  if not m: continue
  kind,s=m.groups()
  r=dict(re.findall(r'(\w+)=([^\s]+)',s));k=(r['family'],r['lane'])
  if kind=='STORE':stores[k]=r
  if kind=='POLICY':policies[k]=r
  if kind=='TOUCH':
   q=r['query']
   assert q not in query[k], (k,q)
   query[k][q]=r
def quantile(v,q): return sorted(v)[min(len(v)-1,int(len(v)*q))]
if mode=='detail':
 w=csv.writer(sys.stdout)
 w.writerow(['family','lane','query','shape','off','length','stored_record_bytes','chunks','plaintext_bytes'])
 for k,v in sorted(query.items()):
  for q,r in v.items(): w.writerow([*k,q,*[r[n] for n in ('shape','off','len','record','chunks','plain')]])
elif mode=='summary':
 w=csv.writer(sys.stdout)
 w.writerow(['family','lane','shape','queries','store_allocated','alloc_delta_vs_model','nominal_price','record_bytes','record_delta_vs_model','record_p95','model_p95','chunks','plain','fewer','more'])
 for (f,l),r in sorted(stores.items()):
  if r['status']!='admitted':
   w.writerow([f,l,'refused']);continue
  base=(f,'joint-sparse-model' if l.startswith('joint-sparse-') else 'joint-stock' if l.startswith('joint-') else 'model')
  data=query[f,l]; origin=query[base]
  if data.keys()!=origin.keys():raise ValueError(f'{f}/{l} nonmatching tape')
  cost=int(r['alloc']);ref=int(stores[base]['alloc'])
  shapes=sorted({q['shape'] for q in data.values()})+['held-all']
  for shape in shapes:
   cases=[q for q,x in data.items() if x['shape']==shape or shape=='held-all' and x['shape'].startswith('held-')]
   a,b=([int(z[q]['record']) for q in cases] for z in (data,origin))
   w.writerow([f,l,shape,len(a),cost,cost-ref,policies.get((f,l),{}).get('nominal',''),sum(a),sum(a)-sum(b),quantile(a,.95),quantile(b,.95),
           *[sum(int(data[q][c]) for q in cases) for c in ('chunks','plain')],
           sum(x<y for x,y in zip(a,b)),sum(x>y for x,y in zip(a,b))])
else:
 raise ValueError(mode)
