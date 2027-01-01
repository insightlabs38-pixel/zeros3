import pathlib,json,hashlib,urllib.parse
import fastavro,pyarrow as pa,pyarrow.parquet as pq,pyarrow.compute as pc
root=pathlib.Path(__file__).resolve().parents[2]/'fixtures/iceberg5056/initial-default-parquet-data'
meta=json.loads((root/'metadata/v5.metadata.json').read_text())
expected={int(x['snapshot-id']):x['rows'] for x in json.loads((root/'expected/scan.json').read_text())['snapshots']}
schemas={s['schema-id']:s for s in meta['schemas']}
origin=urllib.parse.urlparse(meta['location']).path.rstrip('/')+'/'
assert meta['format-version']==3
def local(uri):
 u=urllib.parse.urlparse(uri);assert u.scheme=='file' and not u.netloc and u.path.startswith(origin)
 rel=pathlib.PurePosixPath(u.path[len(origin):]);assert len(rel.parts)==2 and rel.parts[0] in ('data','metadata') and '..' not in rel.parts
 p=root/rel;assert p.is_file();return p
def read_avro(p):
 with p.open('rb') as f:return list(fastavro.reader(f))
types={'long':pa.int64(),'int':pa.int32(),'string':pa.string()}
def projected(v,target):
 p=local(v['file_path']);assert p.stat().st_size==v['file_size_in_bytes']
 q=pq.read_table(p);assert q.num_rows==v['record_count']
 source=json.loads(q.schema.metadata[b'iceberg.schema']);srcids={x['id'] for x in source['fields']}
 byid={int(f.metadata[b'PARQUET:field_id']):f.name for f in q.schema};assert set(byid)==srcids
 cols={}; missing=[]
 for f in target['fields']:
  i=f['id']
  if i in byid:
   a=q[byid[i]];assert a.type==types[f['type']] and (not f['required'] or a.null_count==0)
  else:
   assert i not in srcids
   value=f.get('initial-default')
   assert not f['required'] or value is not None
   a=pa.chunked_array([pa.array([value]*q.num_rows,type=types[f['type']])]);missing.append(i)
  cols[str(i)]=a
 return pa.table(cols),missing,source['schema-id']
for snap in meta['snapshots']:
 fields=schemas[snap['schema-id']];rows=[];parts=[];lineage=[];file_rows=[]
 for m in read_avro(local(snap['manifest-list'])):
  path=local(m['manifest_path']);assert path.stat().st_size==m['manifest_length'] and m['content']==0
  rid=m['first_row_id']
  for e in read_avro(path):
   assert e['status']==1
   v=e['data_file'];assert v['content']==0 and v['file_format']=='PARQUET'
   cur=v.get('first_row_id')
   if cur is None:cur=rid;rid+=v['record_count']
   seq=e['sequence_number'] if e['sequence_number'] is not None else m['sequence_number']
   t,missing,source=projected(v,fields);parts.append((local(v['file_path']).name,t,missing))
   for i,x in enumerate(t.to_pylist()):
    x['1']=str(x['1']);rows.append(x);lineage.append(dict(id=x['1'],row_id=cur+i,seq=seq))
   file_rows.append(dict(file=local(v['file_path']).name,source_schema=source,target_schema=fields['schema-id'],missing_ids=missing,rows=t.num_rows))
 rows.sort(key=lambda x:int(x['1']));lineage.sort(key=lambda x:int(x['id']))
 if snap['snapshot-id'] in expected:assert rows==expected[snap['snapshot-id']]
 else:assert rows==[{'1':'1','2':'alpha'},{'1':'2','2':'bravo'}]
 print(json.dumps(dict(type='snapshot',id=snap['snapshot-id'],schema=fields['schema-id'],rows=rows,files=file_rows,lineage=lineage,upstream_expected=snap['snapshot-id'] in expected),sort_keys=True))
 if fields['schema-id']==2:
  filters=[('quantity=42','3',lambda a:pc.equal(a,42)),('quantity=10','3',lambda a:pc.equal(a,10)),('label=none','5',lambda a:pc.equal(a,'none')),('label_is_null','5',lambda a:pc.is_null(a)),('note_is_null','4',lambda a:pc.is_null(a))]
  for label,i,fn in filters:
   matched={};wrong={}
   for name,t,missing in parts:
    matched[name]=t.filter(fn(t[i]))['1'].to_pylist()
    if int(i) in missing:
     # Naive null-on-missing and mutable write-default are two incorrect
     # projections for historic values; expose actual answer-set difference.
     wrong[name]=dict(null=t.filter(fn(pa.array([None]*t.num_rows,type=t[i].type)))['1'].to_pylist(),write_default=t.filter(fn(pa.array([next(x for x in fields['fields'] if str(x['id'])==i).get('write-default')]*t.num_rows,type=t[i].type)))['1'].to_pylist())
   print(json.dumps(dict(type='predicate',label=label,correct=matched,incorrect_missing_policies=wrong),sort_keys=True))
