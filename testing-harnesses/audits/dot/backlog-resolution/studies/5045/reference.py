import hashlib,json,pathlib,struct,sys,zlib
import pyarrow.parquet as pq
from pyroaring import BitMap,BitMap64
import pyroaring
r=pathlib.Path(__file__).resolve().parents[2];root=r/'fixtures/puffin5045';out=pathlib.Path(sys.argv[1]);out.mkdir(exist_ok=True)
magic=bytes.fromhex('d1d33964')
def dv_blob(vector):
 payload=magic+vector
 return struct.pack('>I',len(payload))+payload+struct.pack('>I',zlib.crc32(payload))
def parse_blob(b):
 assert len(b)>=20
 n=struct.unpack('>I',b[:4])[0];assert n+8==len(b) and b[4:8]==magic and zlib.crc32(b[4:-4])==struct.unpack('>I',b[-4:])[0]
 vals=BitMap64.deserialize(b[8:-4]);return list(vals)
def digest(vals):return hashlib.sha256(b''.join(struct.pack('<Q',x) for x in vals)).hexdigest()
def footer(b):
 assert b[:4]==b[-4:]==b'PFA1' and b[-8:-4]==bytes(4)
 size=struct.unpack('<i',b[-12:-8])[0];at=len(b)-12-size
 assert size>=2 and at>=8 and b[at-4:at]==b'PFA1'
 x=json.loads(b[at:at+size]);last=4
 for q in sorted(x['blobs'],key=lambda x:x['offset']):
  assert last<=q['offset'] and q['length']>=0 and q['offset']+q['length']<=at-4;last=q['offset']+q['length']
 return x,at
def receipt(file,label,off,n,vals,kind,**kw):
 b=file.read_bytes();assert parse_blob(b[off:off+n])==vals
 print(json.dumps(dict(kind=kind,file=file.name,label=label,off=off,length=n,cardinality=len(vals),position_sha=digest(vals),file_sha=hashlib.sha256(b).hexdigest(),min=min(vals) if vals else None,max=max(vals) if vals else None,positions=vals if len(vals)<=15 else None,**kw),sort_keys=True),flush=True)
g=root/'go-dv.puffin';f,_=footer(g.read_bytes());x=f['blobs'][0];assert x['offset']==4 and x['length']==50 and x['properties']['cardinality']=='5'
assert g.read_bytes()[4:54]==(root/'go-dv-payload.bin').read_bytes()
receipt(g,'go-complete-java-payload',4,50,[1,3,5,7,9],'upstream_complete',reference=x['properties']['referenced-data-file'])
receipt(root/'go-dv-payload.bin','java-payload',0,50,[1,3,5,7,9],'upstream_range')
receipt(root/'python-dv-payload.bin','python-externally-generated-range',1,46,[1,4,5],'upstream_range')
for off,n,v in [(1,46,[1,4,7]),(47,48,[0,3,6,9]),(95,42,[0]),(137,50,[1,3,5,7,9]),(187,52,[0,2,4,6,8,9]),(239,44,[0,2])]:
 receipt(root/'python-packed.bin','python-packed-'+str(off),off,n,v,'upstream_range')
for name in ['java-empty.puffin','java-metric.puffin','java-metric-zstd.puffin']:
 p=root/name;f,at=footer(p.read_bytes());assert all(x['type']!='deletion-vector-v1' for x in f['blobs'])
 print(json.dumps(dict(kind='upstream_non_dv',file=name,file_sha=hashlib.sha256(p.read_bytes()).hexdigest(),blobs=len(f['blobs']),footer_offset=at-4),sort_keys=True),flush=True)
# Actual row-predicate positions produced independently in 5043, each as a
# separately named logical data-file instance in the test envelope.
entries=[]
for l in (r/'studies/5043/out/reference.jsonl').read_text().splitlines():
 x=json.loads(l)
 if x['kind']!='actual':continue
 p=pathlib.Path('/tmp/zs-pred5043')/x['delete_file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['delete_sha']
 vals=list(map(int,pq.read_table(p)['pos'].to_pylist()));assert digest(vals)==x['pos_sha']
 entries.append((x['family']+'-'+x['label'], vals, None, x['wire'], 'actual source rows'))
# External Roaring producer controls spanning container families, empty high
# key, gaps and the highest positive 64-bit key.
entries.extend([('array',[1,3,5],None,None,'control'),('bitmap',list(range(0,20000,2)),None,None,'control'),('run',list(range(100000)),None,None,'control'),('multi-high',[1,(1<<32)+5,(1<<48)+7,(1<<63)-1],None,None,'control'),('empty',[],None,None,'control')])
vec=struct.pack('<Q',3)+struct.pack('<I',0)+BitMap().serialize()+struct.pack('<I',2)+BitMap([5,7]).serialize()+struct.pack('<I',5)+BitMap().serialize()
entries.append(('empty-high-key-gaps',[(2<<32)+5,(2<<32)+7],vec,None,'control'))
payload=bytearray(b'PFA1');blobs=[];records=[]
for label,vals,vector,pqbytes,origin in entries:
 if vector is None:
  bm=BitMap64(vals);bm.run_optimize();vector=bm.serialize()
 assert list(BitMap64.deserialize(vector))==vals
 blob=dv_blob(vector);off=len(payload);payload.extend(blob)
 reference='s3://zeros3-reference-dv/'+label+'.parquet'
 blobs.append({'type':'deletion-vector-v1','fields':[2147483645],'snapshot-id':-1,'sequence-number':-1,'offset':off,'length':len(blob),'properties':{'referenced-data-file':reference,'cardinality':str(len(vals))}})
 records.append((label,off,len(blob),vals,reference,pqbytes,origin))
foot=json.dumps({'blobs':blobs,'properties':{'created-by':'independent PyRoaring producer fixture'}},separators=(',',':')).encode()
payload.extend(b'PFA1'+foot+struct.pack('<i',len(foot))+bytes(4)+b'PFA1')
p=out/'mixed-generated.puffin';p.write_bytes(payload);check,at=footer(payload);assert check['blobs']==blobs
for label,off,n,vals,reference,pqbytes,origin in records:
 receipt(p,label,off,n,vals,'external_producer',reference=reference,parquet_position_wire=pqbytes,origin=origin,footer_payload_bytes=len(foot),producer='pyroaring '+pyroaring.__version__)
