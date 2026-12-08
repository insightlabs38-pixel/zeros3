from pathlib import Path
import statistics,sys
r,b=map(Path,sys.argv[1:3])
sizes={}
for row in b.read_text().splitlines():
 if 'LR304 family=' in row:
  m=dict(x.split('=',1) for x in row.split('LR304 ')[1].split())
  sizes[m['family']]=(int(m['storeB']),int(m['packs']),int(m['inlineManifestStored']) if 'inlineManifestStored' in m else None)
print('pin\tfamily\tarm\trows\tpacked\tstore_byte_saving_pct\tpaid_payload_bytes\tenc_cpu_ns\tdec_verify_cpu_ns\tenc_alloc\tdec_alloc')
for p in sorted(r.glob('pin-*.log')):
 rows={}
 for ln in p.read_text().splitlines():
  q=dict(x.split('=',1) for x in ln.split()[1:])
  rows.setdefault((q['family'],q['arm']),[]).append(q)
 for (f,a),v in sorted(rows.items()):
  x=v[0]; assert len(v)==4 and all(j['exact']=='true' and tuple(j[k] for k in ('rows','packed','raw','stored','dictionaryB'))==tuple(x[k] for k in ('rows','packed','raw','stored','dictionaryB')) for j in v)
  whole,packs,_=sizes[f]
  d,raw,stored=map(int,(x['dictionaryB'],x['raw'],x['stored']))
  paid=stored
  if a!='raw':paid+=16*packs
  if d:paid+=(2*(d+96)+16)*packs
  vals=[int(statistics.median(int(z[k]) for z in v)) for k in ('encNS','decHashNS','encAlloc','decAlloc')]
  print(p.stem,f,a,x['rows'],x['packed'],f'{100*(raw-paid)/whole:.3f}',paid,*vals,sep='\t')
