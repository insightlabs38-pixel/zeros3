from pathlib import Path,PurePosixPath
from fastavro import reader
import pyarrow.parquet as pq
import json,sys
root=Path(sys.argv[1])/'lineage_v3';m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3 and m['next-row-id']==12
java={}
for l in Path('studies/5215/out/java-scan.tsv').read_text().splitlines():
 typ,sid,seq,*v=l.split('\t');j=java.setdefault(int(sid),dict(seq=int(seq),rows=[]))
 if typ=='file':j['file']=[v[0],*map(int,v[1:])]
 else:j['rows'].append([int(v[0]),v[1],int(v[2]),int(v[3])])
assert len(java)==3
def loc(uri):
 assert uri.startswith(m['location']+'/');p=PurePosixPath(uri[len(m['location'])+1:]);assert len(p.parts)==2 and '..' not in p.parts and p.parts[0] in ('metadata','data');return root/p
def av(p):
 with p.open('rb') as f:return list(reader(f))
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];actual=[];live=[]
 for ml in av(loc(s['manifest-list'])):
  assert ml['content']==0;frow=ml.get('first_row_id');ms=ml['sequence_number'];mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   st=e['status'];assert st in (0,1,2)
   if st==2:continue
   v=e['data_file'];ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms
   rid=v.get('first_row_id')
   if rid is None:assert frow is not None;rid=frow;frow+=v['record_count']
   p=loc(v['file_path']);assert p.stat().st_size==v['file_size_in_bytes'];t=pq.ParquetFile(p);assert t.metadata.num_rows==4 and t.metadata.num_row_groups==2
   physical=[str(t.schema.column(i)) for i in range(len(t.schema))]
   byid={int(x.metadata[b'PARQUET:field_id']):x.name for x in t.schema_arrow}
   assert byid[1]=='i' and byid[2]=='payload'
   explicit=[0,0];pos=0
   for g in range(t.metadata.num_row_groups):
    for r in t.read_row_group(g).to_pylist():
     rawid=r.get(byid.get(2147483540));rawseq=r.get(byid.get(2147483539));explicit[0]+=rawid is not None;explicit[1]+=rawseq is not None
     actual.append([r['i'],r['payload'],rid+pos if rawid is None else rawid,ds if rawseq is None else rawseq]);pos+=1
   live.append([p.name,rid,ds,fs]);assert explicit==([0,0] if seq==1 else [3,2] if seq==2 else [4,4])
 assert len(live)==1 and java[sid]['file']==live[0] and java[sid]['rows']==actual
 assert len({x[2] for x in actual})==4
 print(json.dumps(dict(snapshot=sid,seq=seq,file=live[0],rows=actual,explicit=explicit),sort_keys=True))
