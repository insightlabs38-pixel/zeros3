from pathlib import Path,PurePosixPath
import json,hashlib,urllib.parse,struct,zlib,datetime,sys
from fastavro import reader
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc
from pyroaring import BitMap64
root=Path(__file__).resolve().parents[2]/'fixtures/impala5072'
ROWID=2147483540;SEQ=2147483539
def dumps(x):return json.dumps(x,sort_keys=True,separators=(',',':'),default=lambda v:v.isoformat() if hasattr(v,'isoformat') else str(v))
def avro(p):
 with p.open('rb') as f:return list(reader(f))
def fieldid(f):
 d=f.metadata or {};x=d.get(b'PARQUET:field_id',d.get(b'iceberg.id'));assert x is not None,f
 return int(x)
def schemaids(fields):
 out={}
 for f in fields:
  fid=fieldid(f);assert fid not in out;out[fid]=f
 return out
def default_value(f):
 v=f.get('initial-default')
 if v is not None and f['type']=='timestamptz':return datetime.datetime.fromisoformat(v)
 return v
def project(f,physical,row,partition):
 fid=f['id'];pf=physical.get(fid)
 if pf is None:
  return partition[fid] if fid in partition else default_value(f)
 v=row[pf.name]
 if v is None:return None
 typ=f['type']
 if isinstance(typ,dict) and typ['type']=='struct':
  assert pa.types.is_struct(pf.type)
  child=schemaids(pf.type)
  return {cf['name']:project(cf,child,v,{}) for cf in typ['fields']}
 if fid in partition:assert v==partition[fid],(f,v,partition)
 return v
def read_case(case):
 path=root/case;p=max((path/'metadata').glob('v*.metadata.json'),key=lambda x:int(x.name.split('.')[0][1:]));m=json.loads(p.read_text());assert m['format-version']==3
 origin=urllib.parse.urlparse(m['location'])
 prefix=origin.path.rstrip('/')+'/'
 def local(uri):
  u=urllib.parse.urlparse(uri)
  assert u.path.startswith(prefix) and (not origin.scheme or (u.scheme,u.netloc)==(origin.scheme,origin.netloc)),(uri,origin)
  rel=PurePosixPath(u.path[len(prefix):]);assert rel.parts[0] in ('data','metadata') and '..' not in rel.parts
  p=path/rel;assert p.is_file(),p
  return p
 def vector(v):
  f=local(v['file_path']);b=f.read_bytes();assert len(b)==v['file_size_in_bytes'] and b[:4]==b[-4:]==b'PFA1'
  n,flags=struct.unpack('<II',b[-12:-4]);assert flags==0 and b[-16-n:-12-n]==b'PFA1'
  footer=json.loads(b[-12-n:-12]);matches=[x for x in footer['blobs'] if (x['offset'],x['length'])==(v['content_offset'],v['content_size_in_bytes'])]
  assert len(matches)==1;x=matches[0]
  assert x['type']=='deletion-vector-v1' and x['properties']['referenced-data-file']==v['referenced_data_file'] and int(x['properties']['cardinality'])==v['record_count'] and not x.get('compression-codec')
  a=x['offset'];z=a+x['length'];assert a>=4 and z<=len(b)-16-n;q=b[a:z]
  assert struct.unpack('>I',q[:4])[0]+8==len(q) and q[4:8]==bytes.fromhex('d1d33964') and zlib.crc32(q[4:-4])==struct.unpack('>I',q[-4:])[0]
  out=list(BitMap64.deserialize(q[8:-4]));assert len(out)==v['record_count']
  return out,dict(path=f.name,offset=a,length=x['length'],physical_size=len(b),footer_blobs=len(footer['blobs']))
 schemas={x['schema-id']:x['fields'] for x in m['schemas']}
 specs={x['spec-id']:x['fields'] for x in m['partition-specs']}
 for snap in m['snapshots']:
  sid=snap['snapshot-id'];seq=snap['sequence-number'];data={};dvs={};manifest_rows=[]
  for ml in avro(local(snap['manifest-list'])):
   mf=local(ml['manifest_path']);assert mf.stat().st_size==ml['manifest_length']
   assigned=ml.get('first_row_id');assert ml['sequence_number']<=seq
   for e in avro(mf):
    v=e['data_file'];status=e['status'];assert status in (0,1,2)
    dseq=e['sequence_number'] if e['sequence_number'] is not None else ml['sequence_number']
    fseq=e['file_sequence_number'] if e['file_sequence_number'] is not None else ml['sequence_number']
    assert 0<=dseq<=fseq<=seq
    if status==2:continue
    uri=v['file_path'];assert local(uri).stat().st_size==v['file_size_in_bytes']
    if ml['content']==0:
     assert v['content']==0 and uri not in data
     first=v.get('first_row_id')
     if first is None and assigned is not None:first=assigned;assigned+=v['record_count']
     data[uri]=(v,dseq,first,ml['partition_spec_id'])
    else:
     assert ml['content']==1 and v['content']==1 and v['file_format']=='PUFFIN'
     ref=v['referenced_data_file'];assert ref not in dvs
     pos,binding=vector(v);dvs[ref]=(pos,dseq,v,binding,ml['partition_spec_id'])
   manifest_rows.append(dict(name=mf.name,content=ml['content'],spec=ml['partition_spec_id'],first=ml.get('first_row_id')))
  assert set(dvs)<=set(data)
  variants=[('historical',snap['schema-id'])]
  if sid==m['current-snapshot-id'] and snap['schema-id']!=m['current-schema-id']:variants.append(('current',m['current-schema-id']))
  for mode,schemaid in variants:
   rows=[];lineage=[];details=[];bindings=[]
   for uri,(v,dseq,first,specid) in sorted(data.items()):
    f=local(uri);t=pq.ParquetFile(f).read() if f.suffix=='.parquet' else orc.ORCFile(f).read()
    assert t.num_rows==v['record_count']
    phys=schemaids(t.schema);part={}
    for x in specs[specid]:
     if x['transform']=='identity':
      assert x['name'] in v['partition'];part[x['source-id']]=v['partition'][x['name']]
    deleted=set()
    if uri in dvs:
     pos,del_seq,dv,bind,dspec=dvs[uri];assert dseq<=del_seq and all(0<=j<t.num_rows for j in pos)
     assert dspec==specid and dv['partition']==v['partition'];deleted=set(pos)
     bindings.append(dict(**bind,partition=v['partition'],positions=pos,data=f.name,data_sequence=dseq,delete_sequence=del_seq))
    nphys=0;inherited=0
    for i,row in enumerate(t.to_pylist()):
     if i in deleted:continue
     a=row[phys[ROWID].name] if ROWID in phys else None
     b=row[phys[SEQ].name] if SEQ in phys else None
     if a is not None:nphys+=1
     else:inherited+=1;a=None if first is None else first+i
     if b is None:b=dseq
     assert a is None or 0<=a<m['next-row-id'];assert 0<=b<=seq
     vals={x['name']:project(x,phys,row,part) for x in schemas[schemaid]}
     rows.append(vals);lineage.append(dict(values=vals,row_id=a,last_sequence=b,physical_position=i))
    details.append(dict(file=f.name,first=first,data_seq=dseq,physical_row_ids=nphys,inherited=inherited,physical_field_ids=sorted(phys),spec=specid,partition=part,rows=t.num_rows))
   rows.sort(key=dumps);lineage.sort(key=lambda x:dumps(x['values']))
   if case.startswith('iceberg_v3_row_lineage'):
    expected=[{'i':i} for i in range(1,min(seq,3)+1)]
    assert rows==expected and [(x['row_id'],x['last_sequence']) for x in lineage]==[(i-1,i) for i in range(1,min(seq,3)+1)],(case,seq,rows,lineage)
    if seq==4:assert sum(x['physical_row_ids'] for x in details)==3 and all(x['first']==3 for x in details)
   if case=='iceberg_v3_dv_multi_partition':
    exp=[{'p':1,'i':10,'s':'a'},{'p':1,'i':11,'s':'b'},{'p':2,'i':20,'s':'c'},{'p':2,'i':21,'s':'d'}]
    if seq==2:
     assert len(bindings)==2 and len({x['path'] for x in bindings})==1 and len({x['offset'] for x in bindings})==2
     exp=[x for x in exp if x['i'] not in (11,21)]
    assert sorted(exp,key=dumps)==rows,(seq,rows,bindings)
   if case=='iceberg_v3_default_value' and schemaid==1:assert rows==[{'i':1,'j':-1},{'i':2,'j':2}]
   if case=='test_complex_default' and schemaid==1:
    assert len(rows)==2 and rows[0]['j'] is None and rows[0]['ts_tz']==datetime.datetime.fromisoformat('2024-01-15T10:30:45.123456+00:00') and rows[1]['j']=={'f1':100,'f2':'hello'}
   if case=='test_default_part' and schemaid==1:
    expected=[{'i':1,'j':-1},{'i':2,'j':-1},{'i':3,'j':5},{'i':4,'j':10}]
    if seq==3:expected.append({'i':5,'j':None})
    assert rows==expected,(seq,rows)
   print(dumps(dict(case=case,snapshot=sid,seq=seq,mode=mode,schema=schemaid,rows=rows,lineage=lineage,files=details,bindings=bindings,manifest_rows=manifest_rows,first=snap.get('first-row-id'),added=snap.get('added-rows'),writer=snap['summary'].get('iceberg-version'))),flush=True)
for c in (sys.argv[1:] or ('iceberg_v3_row_lineage','iceberg_v3_row_lineage_orc','iceberg_v3_dv_multi_partition','iceberg_v3_default_value','test_complex_default','test_default_part')):read_case(c)
