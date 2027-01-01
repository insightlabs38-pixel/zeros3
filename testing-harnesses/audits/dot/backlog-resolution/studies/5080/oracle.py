from pathlib import Path
import hashlib,json,struct
import thriftpy2
from thriftpy2.transport import TMemoryBuffer
from thriftpy2.protocol import TCompactProtocolFactory
root=Path(__file__).resolve().parents[2]
spec=thriftpy2.load('/tmp/zs5080-parquet.thrift',module_name='parquet5080_thrift')
kinds={1:'STRING',2:'MAP',3:'LIST',4:'ENUM',5:'DECIMAL',6:'DATE',7:'TIME',8:'TIMESTAMP',10:'INTEGER',11:'UNKNOWN',12:'JSON',13:'BSON',14:'UUID',15:'FLOAT16',16:'VARIANT',17:'GEOMETRY',18:'GEOGRAPHY',19:'FILE',20:'FINITE_VECTOR'}
for p in sorted((root/'fixtures/impala5072').rglob('*.parquet'))+sorted((root/'fixtures/impala5076').rglob('*.parquet')):
 b=p.read_bytes();assert b[:4]==b[-4:]==b'PAR1';n=struct.unpack('<I',b[-8:-4])[0];raw=b[-8-n:-8]
 m=spec.FileMetaData();m.read(TCompactProtocolFactory().get_protocol(TMemoryBuffer(raw)))
 elems=m.schema;pos=0;leaves=[]
 def visit(path,marks):
  global pos
  e=elems[pos];pos+=1
  lt=e.logicalType
  present=[(i,getattr(lt,name,None)) for i,name in kinds.items() if lt is not None and getattr(lt,name,None) is not None]
  assert len(present)<=1
  mark=None
  if present:
   i,v=present[0];mark=dict(id=i,version=v.specification_version if i==16 else None)
  if path is not None:path=path+[e.name];marks=marks+[mark]
  if e.num_children:
   for _ in range(e.num_children):visit(path or [],marks or [])
  else:leaves.append(dict(path=path,marks=marks))
 visit(None,None);assert pos==len(elems)
 print(json.dumps(dict(path=str(p.relative_to(root)),bytes=len(b),sha256=hashlib.sha256(b).hexdigest(),leaves=leaves),sort_keys=True))
