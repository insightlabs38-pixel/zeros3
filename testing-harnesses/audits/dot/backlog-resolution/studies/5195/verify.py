from pathlib import Path,PurePosixPath
from fastavro import reader
import pyarrow.parquet as pq
import json,urllib.parse,hashlib,sys
root=Path(sys.argv[1]);source=Path('fixtures/impala5072/iceberg_v3_row_lineage/data')
java={}
for line in Path(sys.argv[2] if len(sys.argv)>2 else 'studies/5195/out/java-scan.tsv').read_text().splitlines():
 case,sid,seq,files=line.split('\t');java[(case,int(sid))]=(int(seq),dict((n,(None if f=='null' else int(f),int(ds),int(fs))) for n,f,ds,fs in (x.rsplit(':',3) for x in files.split(','))))
def av(p):
 with p.open('rb') as f:return list(reader(f))
count=0;statuses=[0,0,0]
for case in sorted(p.name for p in root.iterdir() if p.is_dir()):
 p=root/case;m=json.loads((p/'metadata'/(p/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3 and m['next-row-id']==10
 u0=urllib.parse.urlparse(m['location']);prefix=u0.path.rstrip('/')+'/'
 def loc(uri):
  u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(u0.scheme,u0.netloc) and u.path.startswith(prefix);rel=PurePosixPath(u.path[len(prefix):]);assert len(rel.parts)==2 and rel.parts[0] in ('data','metadata') and '..' not in rel.parts;return p/rel
 for snap in m['snapshots']:
  seq=snap['sequence-number'];sid=snap['snapshot-id'];assert java[(case,sid)][0]==seq
  actual={};plans=[];seen_status=[0,0,0];man=[]
  for ml in av(loc(snap['manifest-list'])):
   f=loc(ml['manifest_path']);assert f.stat().st_size==ml['manifest_length'];ms=ml['sequence_number'];assigned=ml.get('first_row_id');counts=[0,0,0];assert ms<=seq
   for e in av(f):
    v=e['data_file'];status=e['status'];assert status in (0,1,2);counts[status]+=1;seen_status[status]+=1
    ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;assert 0<=ds<=fs<=seq
    if status==2:continue
    assert v['content']==0 and v['file_format']=='PARQUET';file=loc(v['file_path']);assert file.stat().st_size==v['file_size_in_bytes'];assert file.read_bytes()==(source/file.name).read_bytes()
    first=v.get('first_row_id')
    if first is None and assigned is not None:first=assigned;assigned+=v['record_count']
    if status==0:assert e['sequence_number'] is not None and e['file_sequence_number'] is not None and v.get('first_row_id') is not None
    assert file.name not in actual;actual[file.name]=(first,ds,fs)
    t=pq.ParquetFile(file).read();assert t.num_rows==v['record_count']==1 and list(t.schema.names)==['i'];row=t['i'][0].as_py();plans.append(dict(file=file.name,value=row,row_id=first,data_seq=ds,file_seq=fs,status=status))
   assert counts==[ml['existing_files_count'],ml['added_files_count'],ml['deleted_files_count']];man.append(dict(file=f.name,seq=ms,first=ml.get('first_row_id'),statuses=counts))
  assert actual==java[(case,sid)][1];assert sorted(x['value'] for x in plans)==([1] if seq==1 else [1,2] if seq==2 else [1,2,3] if seq<=4 else [1,3])
  for x in plans:
   if case=='direct_v3':assert x['row_id']==x['value']-1
   elif seq<=2:assert x['row_id'] is None
   else:assert x['row_id']==3-x['value']
  assert (snap.get('first-row-id') is None)==(case=='upgrade_v2_v3' and seq<=2)
  if seq==4:assert seen_status==[3,0,0] and snap['added-rows']==3
  if seq==5:assert seen_status==[2,0,1]
  if seq==6:assert seen_status==[2,0,0] and snap['added-rows']==2
  statuses=[a+b for a,b in zip(statuses,seen_status)];count+=1
  print(json.dumps(dict(case=case,snapshot=sid,seq=seq,first=snap.get('first-row-id'),added=snap.get('added-rows'),plans=sorted(plans,key=lambda x:x['value']),man=sorted(man,key=lambda x:x['file']),statuses=seen_status,java_exact=True),sort_keys=True))
assert count==len(java)==12 and statuses==[14,12,2],(count,statuses)
