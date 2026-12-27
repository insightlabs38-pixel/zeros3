"""Independent offline reference; never unpickle or execute upstream fixtures."""
from pathlib import Path
import gzip,hashlib,json,pickletools,base64,io,time,statistics,tracemalloc
import msgpack,numpy as np
root=Path(__file__).parent
manifest=json.loads((root/'manifest.json').read_text())
for r in manifest['files']:
 p=root/'external'/r['path']
 assert hashlib.sha256(p.read_bytes()).hexdigest()==r['sha256']
# Snapshot companion uses pickle, but we extract only concrete byte literals
# after independently recognized names using the non-executing opcode parser.
data=gzip.decompress((root/'external/tests/data/snapshot/eagle_snap_data.dat.gz').read_bytes())
expected={}
field=None
for op,arg,pos in pickletools.genops(data):
 if op.name=='SHORT_BINUNICODE' and arg in ('ptype1_pos','ptype1_vel'):field=arg
 elif op.name=='BINBYTES' and field is not None:
  want={'ptype1_pos':24000,'ptype1_vel':12000}[field]
  assert len(arg)==want
  expected[field]=arg;field=None
assert set(expected)=={'ptype1_pos','ptype1_vel'}
arrays={'/PartType1/Coordinates':np.frombuffer(expected['ptype1_pos'],dtype='<f8').reshape(1000,3),'/PartType1/Velocity':np.frombuffer(expected['ptype1_vel'],dtype='<f4').reshape(1000,3)}
class Fragment(io.BytesIO):
 def __init__(self,b,cap):super().__init__(b);self.cap=cap
 def read(self,n=-1):return super().read(self.cap if n<0 else min(n,self.cap))
def streaming(body,fragment):
 u=msgpack.Unpacker(Fragment(body,fragment),raw=False,strict_map_key=False,max_buffer_size=1<<20)
 n=u.read_map_header();header={};h=hashlib.sha256();out=bytearray()
 for _ in range(n):
  k=u.unpack()
  if k=='data':
   for _ in range(u.read_array_header()):
    b=u.unpack();assert isinstance(b,bytes);h.update(b);out.extend(b)
  else:header[k]=u.unpack()
 assert u.tell()==len(body)
 return header,bytes(out),h.hexdigest()
def expected_slice(req):
 src=arrays[req['object']]
 a,b=req['slice'];start,count=a;col,ncol=b
 if isinstance(start,list):
  assert len(start)==len(count)>0
  assert all(n>=0 and x>=0 and x+n<=len(src) for x,n in zip(start,count))
  assert all(start[i]+count[i]<=start[i+1] for i in range(len(start)-1))
  return np.concatenate([src[x:x+n,col:col+ncol] for x,n in zip(start,count)],axis=0)
 return src[start:start+count,col:col+ncol]
rows=[];samples=[];metadata=0
for p in sorted((root/'external/tests/cassettes').rglob('*.gz')):
 q=msgpack.unpackb(gzip.decompress(p.read_bytes()),raw=False,strict_map_key=False)
 for idx,interaction in enumerate(q['interactions']):
  body=interaction['response']['body']['string'];req=msgpack.unpackb(interaction['request']['body'],raw=False,strict_map_key=False)
  value=msgpack.unpackb(body,raw=False,strict_map_key=False)
  if not isinstance(value,dict) or value.get('nd') is not True:metadata+=1;continue
  payload=b''.join(value['data']);oracle=expected_slice(req)
  assert len(payload)==value['nbytes']==oracle.nbytes
  assert value['shape']==list(oracle.shape) and value['type']==oracle.dtype.str
  assert payload==oracle.tobytes(order='C')
  for frag in [1,7,64,4096]:
   header,got,h=streaming(body,frag)
   assert header=={k:v for k,v in value.items() if k!='data'}
   assert got==payload and h==hashlib.sha256(payload).hexdigest()
  alt=json.dumps({**{k:v for k,v in value.items() if k!='data'},'data':[base64.b64encode(x).decode('ascii') for x in value['data']]},separators=(',',':')).encode()
  assert b''.join(base64.b64decode(x) for x in json.loads(alt)['data'])==payload
  first=req['slice'][0][0];multi=isinstance(first,list)
  rows.append(dict(cassette=p.name,response=idx,dataset=req['object'],slice=req['slice'],dtype=value['type'],shape=value['shape'],raw=len(payload),msgpack=len(body),json_base64=len(alt),sha256=hashlib.sha256(payload).hexdigest(),multi=multi))
  samples.append(body)
assert len(rows)>20
# Compare one-pass independent groups of actual recorded arrays, not network.
# Duplicate rows in captures remain independent actual responses.
timings=[]
for repeat in range(5):
 for arm in [repeat%2,1-repeat%2]:
  tracemalloc.start();start=time.perf_counter_ns()
  for body in samples:
   if arm==0:
    v=msgpack.unpackb(body,raw=False,strict_map_key=False);h=hashlib.sha256(b''.join(v['data'])).hexdigest()
   else:_,_,h=streaming(body,4096)
  wall=time.perf_counter_ns()-start;_,peak=tracemalloc.get_traced_memory();tracemalloc.stop()
  timings.append(dict(arm=arm,repeat=repeat,ns=wall,peak_python_bytes=peak))
out=dict(source=manifest['commit'],arrays={k:{'shape':list(v.shape),'dtype':v.dtype.str,'sha256':hashlib.sha256(v.tobytes()).hexdigest()} for k,v in arrays.items()},array_responses=len(rows),metadata_responses=metadata,fragment_controls=len(rows)*4,payload=sum(x['raw'] for x in rows),msgpack=sum(x['msgpack'] for x in rows),json_base64=sum(x['json_base64'] for x in rows),multi_responses=sum(x['multi'] for x in rows),rows=rows,timings=timings)
(root/'results.json').write_text(json.dumps(out,indent=2)+'\n')
print({k:v for k,v in out.items() if k not in ('rows','timings')})
for arm in [0,1]:
 print('arm',arm,'median ns',statistics.median(x['ns'] for x in timings if x['arm']==arm),'median traced peak',statistics.median(x['peak_python_bytes'] for x in timings if x['arm']==arm))
