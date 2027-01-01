from pathlib import Path
import hashlib,json,collections,sys
import pyarrow.parquet as pq,pyarrow.orc as orc,pyarrow as pa
root=Path('.')
ROWID=2147483540;SEQ=2147483539
pins={}
for l in Path('studies/5072/out/inputs.sha256').read_text().splitlines():
 h,p=l.split(None,1);pins[p]=h
for i in (5195,5196):
 for x in json.loads(Path(f'studies/{i}/out/fixture-manifest.json').read_text()):pins[f'fixtures/iceberg{i}/'+x['path']]=x['sha256']
queries=[]
for l in Path('studies/5072/out/initial-reference.jsonl').read_text().splitlines():
 x=json.loads(l)
 if x['case'] not in ('iceberg_v3_row_lineage','iceberg_v3_row_lineage_orc'):continue
 expected={r['values']['i']:(r['row_id'],r['last_sequence']) for r in x['lineage']}
 for f in x['files']:
  queries.append(dict(case=x['case'],seq=x['seq'],path=f'fixtures/impala5072/{x["case"]}/data/{f["file"]}',first=f['first'],data_seq=f['data_seq'],expected=expected,physical_rows=f['rows']))
for i in (5195,5196):
 for l in Path(f'studies/{i}/out/verify.jsonl').read_text().splitlines():
  x=json.loads(l);case=x.get('case','branch_upgrade')
  rr=x['plans'] if i==5195 else x['rows']
  for r in rr:
   name=r['file'] if i==5195 else r['uri'].split('/')[-1];ds=r['data_seq'] if i==5195 else r['data_sequence'];queries.append(dict(case=case,seq=x['seq'],path=f'fixtures/iceberg{i}/{case}/data/{name}',first=r['row_id'],data_seq=ds,expected={r['value']:(r['row_id'],None)},physical_rows=1))
assert len(queries)>45
for cap in (0,2,4,32):
 # Treat source digest as a verified immutable receipt, only read raw file bytes on cache miss.
 cache=collections.OrderedDict();badcache={};raw=dec=errors=bad=rows=peak=0
 for q in queries:
  digest=pins[q['path']];p=Path(q['path']);miss=digest not in cache
  if miss:
   b=p.read_bytes();assert hashlib.sha256(b).hexdigest()==digest;raw+=len(b);dec+=1
   t=pq.ParquetFile(pa.BufferReader(b)).read() if p.suffix=='.parquet' else orc.ORCFile(pa.BufferReader(b)).read();fields={int((f.metadata or {}).get(b'PARQUET:field_id',(f.metadata or {}).get(b'iceberg.id'))):f.name for f in t.schema};phys=[]
   for row in t.to_pylist():phys.append((row[fields[1]],row[fields[ROWID]] if ROWID in fields else None,row[fields[SEQ]] if SEQ in fields else None))
   if cap:
    cache[digest]=(phys,len(b));cache.move_to_end(digest)
    while len(cache)>cap:cache.popitem(last=False)
  else:phys,_=cache[digest];cache.move_to_end(digest)
  peak=max(peak,sum(n for _,n in cache.values()));assert len(phys)==q['physical_rows']
  # Physical reserved columns win, missing row IDs use exact manifest lineage.
  actual=[]
  for pos,(v,rid,seq) in enumerate(phys):
   if rid is None:rid=None if q['first'] is None else q['first']+pos
   seq=q['data_seq'] if seq is None else seq
   expected=q['expected'][v]
   if rid!=expected[0] or expected[1] is not None and seq!=expected[1]:errors+=1
   actual.append((v,rid,seq));rows+=1
  # Invalid cache of already-interpreted row identities with physical-digest key only.
  if digest in badcache:
   prev=badcache[digest];assert len(prev)==len(actual);bad+=sum(a!=b for a,b in zip(prev,actual))
  else:badcache[digest]=actual
 assert errors==0 and bad>0
 print(json.dumps(dict(cap_entries=cap,queries=len(queries),rows=rows,raw_file_input=raw,decodes=dec,physical_cache_source_bytes_peak=peak,exact=True,digest_only_interpreted_wrong_rows=bad),sort_keys=True))
