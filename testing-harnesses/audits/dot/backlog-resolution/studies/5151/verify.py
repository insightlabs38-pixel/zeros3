"""Independent PyArrow value, physical footer, generation receipt and prefix comparison."""
import gzip,hashlib,json,pathlib,sys
import pyarrow.parquet as pq
out=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);events=[json.loads(s) for s in gzip.open(src,'rt')]
assert len(events)==21559
rows=json.loads((out/'receipt.json').read_text());prev={};count=0
for r in rows:
 p=out/r['file'];b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==r['sha']
 off=len(b)-8-int.from_bytes(b[-8:-4],'little');assert off==r['prefix'];assert hashlib.sha256(b[:off]).hexdigest()==r['prefix_sha']
 f=pq.ParquetFile(p);meta=f.metadata.metadata
 assert meta[b'zeros3.commitment'].decode()==r['commitment'] and int(meta[b'zeros3.generation'])==r['generation'] and meta[b'zeros3.schema_hash'].decode()==r['schema']
 mapping=json.loads(meta[b'zeros3.fields']);assert [m['id'] for m in mapping]==[1,2]
 tab=f.read();ids=list(range(r['start'],r['start']+r['count']))
 sizes=[events[i]['v']+(1000+i-17 if r['phase']==2 and 17<=i<37 else 0) for i in ids]
 assert tab['id'].to_pylist()==ids and tab['size'].to_pylist()==sizes
 assert all(tab[m['state']].to_pylist()==[2]*len(ids) for m in mapping)
 key=(r['width'],r['start'])
 old=prev.get(key)
 if old:
  assert old['sha']!=r['sha'] and old['generation']<r['generation']
  same=r['phase']==1 or r['start']!=0
  assert (old['prefix_sha']==r['prefix_sha'])==same
 prev[key]=r;count+=1
 print(json.dumps(dict(file=r['file'],rows=len(ids),parquet_bytes=len(b),data_prefix=off,source_generation=r['generation'],source_commitment=r['commitment'],exact=True)),flush=True)
assert count==3*(43+11)
