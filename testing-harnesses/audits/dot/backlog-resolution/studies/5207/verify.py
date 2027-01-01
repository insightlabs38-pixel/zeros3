from pathlib import Path,PurePosixPath
from fastavro import reader
import pyarrow.parquet as pq
import json,urllib.parse,sys
root=Path(sys.argv[1])/'partition_evolution';m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3 and len(m['partition-specs'])==3
specs={s['spec-id']:s['fields'] for s in m['partition-specs']};assert [len(specs[i]) for i in range(3)]==[0,1,1];assert specs[1][0]['transform']=='identity' and specs[2][0]['transform']=='truncate[2]'
origin=urllib.parse.urlparse(m['location']);prefix=origin.path.rstrip('/')+'/'
def loc(uri):
 u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(origin.scheme,origin.netloc) and u.path.startswith(prefix);r=PurePosixPath(u.path[len(prefix):]);assert len(r.parts)==2 and r.parts[0] in ('metadata','data') and '..' not in r.parts;return root/r
def av(p):
 with p.open('rb') as f:return list(reader(f))
java={}
for l in Path('studies/5207/out/java-scan.tsv').read_text().splitlines():
 case,sid,seq,rows=l.split('\t');assert case=='partition_evolution';java[int(sid)]=(int(seq),{n:(None if f=='null' else int(f),int(ds),int(fs),int(sp),d.split('+') if d else []) for n,f,ds,fs,sp,d in (x.rsplit(':',5) for x in rows.split(','))})
source=Path('fixtures/impala5072/iceberg_v3_row_lineage/data');old1=source/'00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet';old2=source/'00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet'
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];data=[];deletes=[]
 for ml in av(loc(s['manifest-list'])):
  ms=ml['sequence_number'];sp=ml['partition_spec_id'];first=ml.get('first_row_id');mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   v=e['data_file'];st=e['status'];assert st in (0,1,2);assert st!=0 or (e['sequence_number'] is not None and e['file_sequence_number'] is not None)
   if st==2:continue
   ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;assert 0<=ds<=fs<=seq;p=loc(v['file_path']);assert p.stat().st_size==v['file_size_in_bytes'];t=pq.ParquetFile(p).read();assert t.num_rows==v['record_count']==1 and v['file_format']=='PARQUET' and int(t.schema[0].metadata[b'PARQUET:field_id'])==1;val=t['i'][0].as_py();part=v['partition']
   if sp==0:assert part=={}
   else:assert part=={specs[sp][0]['name']:val if sp==1 else val-(val%2)}
   if ml['content']==0:
    assert v['content']==0 and p.read_bytes()==(old1 if p.name=='old1.parquet' else old2).read_bytes();rid=v.get('first_row_id')
    if rid is None and first is not None:rid=first;first+=1
    data.append(dict(file=p.name,rid=rid,ds=ds,fs=fs,spec=sp,partition=part,i=val))
   else:
    assert v['content']==2 and v['equality_ids']==[1] and val==2;deletes.append(dict(file=p.name,ds=ds,fs=fs,spec=sp,partition=part,i=val))
 actual={};survivors=[]
 for d in data:
  cand=sorted((x for x in deletes if x['ds']>d['ds'] and (not specs[x['spec']] or x['spec']==d['spec'] and x['partition']==d['partition'])),key=lambda x:x['file']);actual[d['file']]=(d['rid'],d['ds'],d['fs'],d['spec'],[x['file'] for x in cand]);
  if not any(x['i']==d['i'] for x in cand):survivors.append(dict(i=d['i'],file=d['file'],rid=d['rid']))
 assert (seq,actual)==java[sid];values=sorted(x['i'] for x in survivors);assert values==([1] if seq in (1,3,5) else [1,2]);assert len(deletes)==(0 if seq<=2 else 1 if seq<=4 else 2)
 print(json.dumps(dict(snapshot=sid,seq=seq,candidates=actual,delete_files=deletes,survivors=survivors,java_exact=True),sort_keys=True))
assert len(java)==len(m['snapshots'])==6
