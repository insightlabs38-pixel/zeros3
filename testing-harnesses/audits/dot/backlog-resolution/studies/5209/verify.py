from pathlib import Path, PurePosixPath
import hashlib,json,sys,urllib.parse
from fastavro import reader
import pyarrow.parquet as pq
root=Path(sys.argv[1])/'scale_v3'
src=Path('fixtures/impala5072/iceberg_v3_row_lineage/data')
data_map=dict(x.split('\t') for x in (root/'data-map.tsv').read_text().splitlines())
assert len(data_map)==4126 and len(set(data_map.values()))==3
body={}
for f in set(data_map.values()):
 p=src/f;t=pq.ParquetFile(p).read()
 assert t.num_rows==1 and int(t.schema[0].metadata[b'PARQUET:field_id'])==1
 b=p.read_bytes();body[f]=(b,t['i'][0].as_py())
assert sorted(v[1] for v in body.values())==[1,2,3]
for f,orig in data_map.items():
 assert Path(f).name==f and Path(orig).name==orig
 p=root/'data'/f;b=body[orig][0]
 if p.exists():assert p.read_bytes()==b
 else:p.write_bytes(b)
java={}
for l in Path('studies/5209/out/java-summary.tsv').read_text().splitlines():
 sid,seq,n,attached,digest=l.split('\t');java[int(sid)]=(int(seq),int(n),int(attached),digest)
assert len(java)==10
m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text())
assert m['format-version']==3
origin=urllib.parse.urlparse(m['location']);prefix=origin.path.rstrip('/')+'/'
def loc(uri):
 u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(origin.scheme,origin.netloc) and u.path.startswith(prefix)
 p=PurePosixPath(u.path[len(prefix):]);assert len(p.parts)==2 and p.parts[0] in ('metadata','data') and '..' not in p.parts
 return root/p
def av(p):
 with p.open('rb') as f:return list(reader(f))
specs={s['spec-id']:s['fields'] for s in m['partition-specs']}
assert len(specs)==1 and specs[0][0]['transform']=='identity'
dels={}
for p in (root/'data').glob('eq*.parquet'):
 t=pq.ParquetFile(p).read();assert t.num_rows==1 and int(t.schema[0].metadata[b'PARQUET:field_id'])==1
 dels[p.name]=t['i'][0].as_py()
assert sorted(dels.values())==[1,2,3]
for s in m['snapshots']:
 sid=s['snapshot-id'];seq=s['sequence-number'];data=[];deletes=[];entries=0
 mp=loc(s['manifest-list']);metadata_bytes=mp.stat().st_size+(root/'metadata'/(root/'metadata/current.txt').read_text().strip()).stat().st_size
 for ml in av(mp):
  ms=ml['sequence_number'];sp=ml['partition_spec_id'];f_row=ml.get('first_row_id');mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length'];metadata_bytes+=mf.stat().st_size
  for e in av(mf):
   entries+=1;v=e['data_file'];st=e['status'];assert st in (0,1,2)
   if st==2:continue
   ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;assert 0<=ds<=fs<=seq
   p=loc(v['file_path']);assert p.stat().st_size==v['file_size_in_bytes'] and v['record_count']==1 and v['file_format']=='PARQUET'
   if ml['content']==0:
    assert v['content']==0 and p.name in data_map
    val=body[data_map[p.name]][1];rid=v.get('first_row_id')
    if rid is None and f_row is not None:rid=f_row;f_row+=1
    data.append((p.name,rid,ds,fs,sp,val))
   else:
    assert v['content']==2 and v['equality_ids']==[1] and p.name in dels
    val=dels[p.name];deletes.append((p.name,ds,sp,val))
   assert v['partition']=={'i':val}
 lines=[];attached=0;survivors=0
 for f,rid,ds,fs,sp,val in data:
  cand=sorted(x[0] for x in deletes if x[1]>ds and x[2]==sp and x[3]==val);attached+=len(cand)
  if not cand:survivors+=1
  lines.append(f'{f}\t{rid if rid is not None else "null"}\t{ds}\t{fs}\t{sp}\t{"+".join(cand)}\n')
 digest=hashlib.sha256(''.join(sorted(lines)).encode()).hexdigest()
 assert (seq,len(data),attached,digest)==java[sid],(sid,seq,len(data),attached,digest,java[sid])
 assert survivors==(seq*512 if seq<=8 else 0 if seq==9 else 30)
 print(json.dumps(dict(snapshot=sid,seq=seq,files=len(data),attached=attached,live_rows=survivors,digest=digest,metadata_bytes=metadata_bytes,entries=entries),sort_keys=True))
