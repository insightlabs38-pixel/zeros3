from pathlib import Path,PurePosixPath
from fastavro import reader
import pyarrow.parquet as pq
import urllib.parse,json,sys
root=Path(sys.argv[1])/'branch_upgrade';source=Path('fixtures/impala5072/iceberg_v3_row_lineage/data')
m=json.loads((root/'metadata'/(root/'metadata/current.txt').read_text().strip()).read_text());assert m['format-version']==3 and m['next-row-id']==6
refs={k:v['snapshot-id'] for k,v in m['refs'].items()};assert set(refs)=={'main','left','right'}
java={}
for line in Path(sys.argv[2] if len(sys.argv)>2 else 'studies/5196/out/java-scan.tsv').read_text().splitlines():
 case,sid,seq,files=line.split('\t');assert case=='branch_upgrade';java[int(sid)]=(int(seq),dict((n,(None if f=='null' else int(f),int(ds),int(fs))) for n,f,ds,fs in (x.rsplit(':',3) for x in files.split(','))))
def av(path):
 with path.open('rb') as f:return list(reader(f))
u0=urllib.parse.urlparse(m['location']);prefix=u0.path.rstrip('/')+'/'
def loc(uri):
 u=urllib.parse.urlparse(uri);assert (u.scheme,u.netloc)==(u0.scheme,u0.netloc) and u.path.startswith(prefix);r=PurePosixPath(u.path[len(prefix):]);assert len(r.parts)==2 and r.parts[0] in ('metadata','data') and '..' not in r.parts;return root/r
out={};physical={}
for sn in m['snapshots']:
 sid=sn['snapshot-id'];seq=sn['sequence-number'];live={};vals=[]
 for ml in av(loc(sn['manifest-list'])):
  assert ml['content']==0;first=ml.get('first_row_id');ms=ml['sequence_number'];mf=loc(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
  for e in av(mf):
   d=e['data_file'];assert e['status']==1 and d['content']==0 and d['file_format']=='PARQUET';p=loc(d['file_path']);assert p.stat().st_size==d['file_size_in_bytes'] and p.read_bytes()==(source/p.name).read_bytes()
   ds=e['sequence_number'] if e['sequence_number'] is not None else ms;fs=e['file_sequence_number'] if e['file_sequence_number'] is not None else ms;f=d.get('first_row_id')
   if f is None and first is not None:f=first;first+=d['record_count']
   assert p.name not in live and 0<=ds<=fs<=seq;live[p.name]=(f,ds,fs);t=pq.ParquetFile(p).read();assert t.num_rows==d['record_count']==1;val=t['i'][0].as_py();vals.append(dict(value=val,row_id=f,data_sequence=ds,file_sequence=fs,uri=d['file_path']))
   physical[p.name]=p.read_bytes()
 assert (seq,live)==java[sid];assert sorted(x['value'] for x in vals)==([1] if seq==1 else [1,2] if seq==2 else [1,2,3]);out[sid]=sorted(vals,key=lambda x:x['value']);print(json.dumps(dict(snapshot=sid,seq=seq,parent=sn.get('parent-snapshot-id'),ref=[k for k,v in refs.items() if v==sid],rows=out[sid],java_exact=True,first=sn.get('first-row-id'),added=sn.get('added-rows')),sort_keys=True))
assert len(out)==4 and len(physical)==3;main,left,right=(out[refs[k]] for k in ('main','left','right'));assert [x['row_id'] for x in main]==[None,None];assert [x['row_id'] for x in left]==[2,1,0] and [x['row_id'] for x in right]==[5,4,3];assert [x['uri'] for x in left]==[x['uri'] for x in right];assert [x['data_sequence'] for x in left]==[1,2,3] and [x['data_sequence'] for x in right]==[1,2,4]
