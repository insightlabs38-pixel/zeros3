from pathlib import Path,PurePosixPath
from fastavro import reader
import pyarrow.parquet as pq
import json,urllib.parse,sys
root=Path(sys.argv[1])/'legacy_delete_upgrade';src=Path('fixtures/impala5072/iceberg_v3_row_lineage/data');m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3
u0=urllib.parse.urlparse(m['location']);prefix=u0.path.rstrip('/')+'/'
def loc(uri):
 u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(u0.scheme,u0.netloc) and u.path.startswith(prefix);r=PurePosixPath(u.path[len(prefix):]);assert len(r.parts)==2 and r.parts[0] in ('metadata','data') and '..' not in r.parts;return root/r
def av(p):
 with p.open('rb') as f:return list(reader(f))
java={}
for l in Path(sys.argv[2] if len(sys.argv)>2 else 'studies/5198/out/java-scan.tsv').read_text().splitlines():
 case,sid,seq,rows=l.split('\t');assert case=='legacy_delete_upgrade';java[int(sid)]=(int(seq),{n:(None if f=='null' else int(f),int(ds),int(fs),d.split('+') if d else []) for n,f,ds,fs,d in (x.rsplit(':',4) for x in rows.split(','))})
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];data=[];deletes=[]
 for ml in av(loc(s['manifest-list'])):
  ms=ml['sequence_number'];first=ml.get('first_row_id');mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   f=e['data_file'];status=e['status'];assert status==1;ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;assert 0<=ds<=fs<=seq
   uri=f['file_path'];p=loc(uri);assert p.stat().st_size==f['file_size_in_bytes'];t=pq.ParquetFile(p).read();assert t.num_rows==f['record_count']==1 and f['file_format']=='PARQUET';r=t.to_pylist()[0];ids=[int((x.metadata or {})[b'PARQUET:field_id']) for x in t.schema]
   if ml['content']==0:
    assert f['content']==0 and ids==[1];orig=src/(p.name if p.name!='new-value2.parquet' else '00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet');assert p.read_bytes()==orig.read_bytes();rid=f.get('first_row_id')
    if rid is None and first is not None:rid=first;first+=1
    data.append(dict(uri=uri,file=p.name,rid=rid,ds=ds,fs=fs,i=r['i']))
   else:
    assert f['content'] in (1,2)
    if f['content']==1:assert ids==[2147483546,2147483545] and r['pos']==0
    else:assert ids==[1] and f['equality_ids']==[1] and r['i']==2
    deletes.append(dict(file=p.name,kind=f['content'],ds=ds,fs=fs,row=r))
 actual={};survivors=[]
 for d in data:
  cand=sorted((x for x in deletes if (d['ds']<=x['ds'] if x['kind']==1 else d['ds']<x['ds'])),key=lambda x:x['file']);actual[d['file']]=(d['rid'],d['ds'],d['fs'],[x['file'] for x in cand]);removed=any((x['row']['file_path']==d['uri'] and x['row']['pos']==0) if x['kind']==1 else x['row']['i']==d['i'] for x in cand)
  if not removed:survivors.append(dict(i=d['i'],rid=d['rid'],file=d['file']))
 assert (seq,actual)==java[sid];values=sorted(x['i'] for x in survivors);assert values==([1] if seq==1 else [1,2] if seq==2 else [1,2,3] if seq==3 else [3] if seq==4 else [2,3]);assert len(deletes)==(0 if seq<=3 else 2)
 if seq==5:assert len(survivors)==2 and actual['new-value2.parquet'][3]==[] and all(x['rid'] is not None for x in survivors)
 print(json.dumps(dict(snapshot=sid,seq=seq,candidates=actual,delete_files=deletes,survivors=survivors,java_exact=True),sort_keys=True))
assert len(m['snapshots'])==len(java)==5
