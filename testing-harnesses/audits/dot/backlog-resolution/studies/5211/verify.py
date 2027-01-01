from pathlib import Path
import json,math,struct,sys
from fastavro import reader
import pyarrow.parquet as pq
root=Path(sys.argv[1])/'typed_v3'
m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text())
def loc(u):
 assert u.startswith(m['location']+'/')
 p=Path(u[len(m['location'])+1:]);assert len(p.parts)==2 and p.parts[0] in ('metadata','data') and '..' not in p.parts
 return root/p
def av(p):
 with p.open('rb') as f:return list(reader(f))
def key(p):
 f=p['f']
 return (p['s'],p['d'],None if f is None else 'nan' if math.isnan(f) else struct.pack('>d',f).hex())
java={}
for l in Path('studies/5211/out/java-scan.tsv').read_text().splitlines():
 sid,seq,n,r,ds,fs,d=l.split('\t');java.setdefault(int(sid),{})[n]=(None if r=='null' else int(r),int(ds),int(fs),d.split('+') if d else [])
assert len(java)==3
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];data=[];deletes=[]
 for ml in av(loc(s['manifest-list'])):
  ms=ml['sequence_number'];sp=ml['partition_spec_id'];rid=ml.get('first_row_id');mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   v=e['data_file'];st=e['status'];assert st in (0,1,2)
   if st==2:continue
   ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms
   p=loc(v['file_path']);assert p.stat().st_size==v['file_size_in_bytes'];t=pq.ParquetFile(p).read()
   assert t.num_rows==v['record_count']==1 and int(t.schema[0].metadata[b'PARQUET:field_id'])==1
   part=key(v['partition']);val=t['id'][0].as_py()
   if ml['content']==0:
    assert v['content']==0 and key(t.to_pylist()[0])==part
    first=v.get('first_row_id')
    if first is None and rid is not None:first=rid;rid+=1
    data.append((p.name,first,ds,fs,sp,part,val))
   else:
    assert v['content']==2 and v['equality_ids']==[1]
    deletes.append((p.name,ds,sp,part,val))
 actual={};surv=[]
 for name,r,ds,fs,sp,part,val in data:
  d=sorted(x for x in deletes if x[1]>ds and x[2]==sp and x[3]==part)
  actual[name]=(r,ds,fs,[x[0] for x in d])
  if not any(x[4]==val for x in d):surv.append((name,val))
 assert actual==java[sid]
 assert len(surv)==(7 if seq==1 else 3 if seq==2 else 4),surv
 print(json.dumps(dict(snapshot=sid,seq=seq,files=actual,survivors=sorted(surv)),sort_keys=True))
