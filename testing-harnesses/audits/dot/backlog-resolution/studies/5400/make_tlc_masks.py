import base64,gzip,hashlib,json,pathlib
import numpy as np,pyarrow.parquet as pq
P=pathlib.Path(__file__).resolve().parents[2];records=[];sources=[]
for i in (5397,5398):
 out=json.load(open(P/f'studies/{i}/out/reference.json'))
 for s in out['sources']:
  p=pathlib.Path(f'/tmp/zs-tlc{i}')/s['name'];assert hashlib.sha256(p.read_bytes()).hexdigest()==s['sha256'];sources.append(s)
  q=pq.ParquetFile(p);n=q.metadata.num_rows;assert n==s['rows'];names=q.schema_arrow.names;mask={name:np.empty(n,dtype=bool) for name in names};at=0
  for b in q.iter_batches(batch_size=131072):
   for j,name in enumerate(names):mask[name][at:at+b.num_rows]=np.asarray(b.column(j).is_valid(),dtype=bool)
   at+=b.num_rows
  assert at==n
  for r in out['results']:
   if r['file']!=s['name']:continue
   for name in r['names']:
    if name in mask:m=mask[name]
    else:
     op=' and ' if ' and ' in name else ' or ';a,b=name.split(op);m=mask[a]&mask[b] if op==' and ' else mask[a]|mask[b]
    b=np.packbits(m,bitorder='little').tobytes();assert hashlib.sha256(b).hexdigest()==r['mask_sha'] and int(m.sum())==r['valid']
   records.append(dict(station=s['name'],names=r['names'],n=n,valid=r['valid'],sha256=r['mask_sha'],packed=base64.b64encode(b).decode()))
with open(P/'studies/5400/out/tlc-validity.json.gz','wb') as f:
 with gzip.GzipFile(filename='',fileobj=f,mode='wb',mtime=0) as z:z.write((json.dumps(dict(sources=sources,records=records),sort_keys=True,separators=(',',':'))+'\n').encode())
print('masks',len(records),'SHA',hashlib.sha256((P/'studies/5400/out/tlc-validity.json.gz').read_bytes()).hexdigest())
