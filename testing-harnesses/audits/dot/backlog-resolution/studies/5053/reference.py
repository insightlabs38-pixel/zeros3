import pathlib,json,hashlib,struct,zlib,urllib.parse
from fastavro import reader
import pyarrow.parquet as pq
from pyroaring import BitMap64
root=pathlib.Path(__file__).resolve().parents[2]/'fixtures/iceberg5053/deletion-vector-parquet-data'
meta=json.loads((root/'metadata/v3.metadata.json').read_text())
expected={int(x['snapshot-id']):x['rows'] for x in json.loads((root/'expected/scan.json').read_text())['snapshots']}
assert meta['format-version']==3
# The public test corpus was produced in a different machine's /tmp. Resolve
# exact verified fixture-relative paths only, never open the embedded location.
origin=urllib.parse.urlparse(meta['location']).path.rstrip('/')+'/'
def local(uri):
 u=urllib.parse.urlparse(uri);assert u.scheme=='file' and not u.netloc and u.path.startswith(origin)
 rel=pathlib.PurePosixPath(u.path[len(origin):]);assert len(rel.parts)==2 and rel.parts[0] in ('data','metadata') and '..' not in rel.parts
 p=root/rel;assert p.is_file();return p
def avro(p):
 with p.open('rb') as f:return list(reader(f))
def vector(entry):
 p=local(entry['file_path']);b=p.read_bytes();assert len(b)==entry['file_size_in_bytes'] and b[:4]==b[-4:]==b'PFA1'
 n,flags=struct.unpack('<II',b[-12:-4]);assert flags==0 and b[-16-n:-12-n]==b'PFA1'
 footer=json.loads(b[-12-n:-12]);matches=[x for x in footer['blobs'] if (x['offset'],x['length'])==(entry['content_offset'],entry['content_size_in_bytes'])]
 assert len(matches)==1
 x=matches[0];assert x['type']=='deletion-vector-v1' and x['properties']['referenced-data-file']==entry['referenced_data_file'] and int(x['properties']['cardinality'])==entry['record_count'] and x['snapshot-id']==x['sequence-number']==-1 and not x.get('compression-codec')
 a,z=x['offset'],x['offset']+x['length'];assert a>=4 and z<=len(b)-16-n
 q=b[a:z];assert struct.unpack('>I',q[:4])[0]+8==len(q) and q[4:8]==bytes.fromhex('d1d33964') and zlib.crc32(q[4:-4])==struct.unpack('>I',q[-4:])[0]
 vals=list(BitMap64.deserialize(q[8:-4]));assert len(vals)==entry['record_count']
 return vals,x,footer.get('properties',{})
all_lineage={}
for snap in meta['snapshots']:
 sid=snap['snapshot-id'];ml=avro(local(snap['manifest-list']));data={};dv={};nfiles=0
 for manifest in ml:
  assert manifest['sequence_number']<=snap['sequence-number']
  p=local(manifest['manifest_path']);assert p.stat().st_size==manifest['manifest_length']
  entries=avro(p);assigned=manifest.get('first_row_id')
  for e in entries:
   if e['status']==2:continue
   assert e['status'] in (0,1)
   seq=e['sequence_number'] if e['sequence_number'] is not None else manifest['sequence_number']
   fseq=e['file_sequence_number'] if e['file_sequence_number'] is not None else manifest['sequence_number']
   v=e['data_file'];assert 0<=seq<=fseq<=snap['sequence-number']
   if manifest['content']==0:
    assert v['content']==0 and v['file_format']=='PARQUET' and v['file_path'] not in data
    rid=v.get('first_row_id')
    if rid is None:
     assert assigned is not None;rid=assigned;assigned+=v['record_count']
    data[v['file_path']]=(v,seq,rid)
   else:
    assert manifest['content']==1 and v['content']==1 and v['file_format']=='PUFFIN' and v.get('first_row_id') is None
    name=v['referenced_data_file'];assert name not in dv
    positions,blob,writer=vector(v)
    dv[name]=(positions,seq,v,writer)
 assert all(name in data for name in dv)
 out=[];lineage=[];details=[]
 for uri,(v,seq,rid) in sorted(data.items()):
  p=local(uri);assert p.stat().st_size==v['file_size_in_bytes'];q=pq.read_table(p);assert q.num_rows==v['record_count']
  deleted=set()
  if uri in dv:
   positions,dseq,de,writer=dv[uri];assert seq<=dseq and all(0<=i<q.num_rows for i in positions);deleted=set(positions)
   details.append(dict(data_file=p.name,puffin=local(de['file_path']).name,offset=de['content_offset'],length=de['content_size_in_bytes'],physical_file_size=de['file_size_in_bytes'],positions=positions,data_seq=seq,delete_seq=dseq,writer=writer))
  for pos,row in enumerate(q.to_pylist()):
   if pos in deleted:continue
   out.append({'1':str(row['id']),'2':row['data'],'3':row['count']})
   lineage.append(dict(id=row['id'],row_id=rid+pos,last_updated_sequence_number=seq))
 out.sort(key=lambda x:int(x['1']));lineage.sort(key=lambda x:x['id'])
 assert out==expected[sid]
 # Compare the same surviving rows across snapshots; deletion cannot renumber.
 for row in lineage:
  if row['id'] in all_lineage:assert all_lineage[row['id']]==row
  else:all_lineage[row['id']]=row
 print(json.dumps(dict(snapshot=sid,seq=snap['sequence-number'],added_rows=snap['added-rows'],first_row_id=snap['first-row-id'],manifests=len(ml),data_files=len(data),vectors=len(dv),physical_rows=sum(x[0]['record_count'] for x in data.values()),visible_rows=len(out),row_sha=hashlib.sha256(json.dumps(out,sort_keys=True,separators=(',',':')).encode()).hexdigest(),lineage=lineage,bindings=details,exact_upstream_rows=True),sort_keys=True))
