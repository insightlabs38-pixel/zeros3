from pathlib import Path
import json,statistics,re
root=Path(__file__).resolve().parent/'raw'
cases={}
source={}
for r in range(3):
 for a in range(3):
  p=root/f'r{r}-m{a}.log'
  for line in p.read_text().splitlines():
   if 'MA3714 fixture ' in line:
    d=dict(re.findall(r'(\w+)=([^\s]+)',line))
    source.setdefault(d['family'],{})[r,a]=d['hash']
   if 'MA3714 price ' in line:
    d=dict(re.findall(r'(\w+)=([^\s]+)',line))
    k=tuple(d[n] for n in ['family','shape','request'])
    cases.setdefault(k,{}).setdefault((r,a),[]).append((int(d['ns']),int(d['bytes']),int(d['demand'])))
want={(r,a) for r in range(3) for a in range(3)}
assert len(cases)>=11
assert all(set(v)==want and len(set(v.values()))==1 for v in source.values())
out={}
for k,v in cases.items():
 assert set(v)==want and len({len(x) for x in v.values()})==1
 out['/'.join(k)]={str(a):{field:statistics.median(n[j] for r in range(3) for n in v[r,a]) for j,field in enumerate(('ns','bytes','demand'))} for a in range(3)}
print(json.dumps({'fixture_sha256':{k:v[0,0] for k,v in source.items()},'estimated_medians':out},indent=2,sort_keys=True))
