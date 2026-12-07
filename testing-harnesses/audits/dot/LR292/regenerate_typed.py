import csv,struct,hashlib
from pathlib import Path
o=Path('inputs')
group={'m4-training': [],'m4-held-out': [],'noaa-mlo': []}
with (o/'Hourly-train.csv').open() as f:
 rows=csv.reader(f);next(rows)
 for who,*vv in rows:
  v=[float(x) for x in vv if x.strip() not in ('','NA')]
  if len(v)>=128:group['m4-held-out' if int(who[1:])%5==0 else 'm4-training'].extend(v)
with (o/'co2_mm_mlo.csv').open() as f:
 group['noaa-mlo']=[float(r['average']) for r in csv.DictReader(f) if 0<float(r['average'])<1500]
for key,v in group.items():
 b=struct.pack(f'<{len(v)}d',*v);(o/(key+'.f64')).write_bytes(b)
 print(hashlib.sha256(b).hexdigest(), ' inputs/'+key+'.f64')
