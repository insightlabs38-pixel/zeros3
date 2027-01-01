from pathlib import Path
import hashlib,json,re,pyarrow as pa,pyarrow.parquet as pq
root=Path(__file__).resolve().parents[2];src=root/'fixtures/impala5072';out=Path('/tmp/zs-pqids5073');out.mkdir(exist_ok=True)
def field(name,typ,id=None):return pa.field(name,typ,metadata=None if id is None else {b'PARQUET:field_id':str(id).encode()})
# Actual Arrow-produced optional presence, signed IDs, and nested ancestry.
fields=[field('none',pa.int32()),field('zero',pa.int32(),0),field('negative',pa.int64(),-7),field('same1',pa.string(),9),field('same2',pa.string(),9),field('parent',pa.struct([field('child',pa.int64(),33),field('missing',pa.int32())]),20)]
row={'none':1,'zero':2,'negative':3,'same1':'x','same2':'y','parent':{'child':4,'missing':5}}
pq.write_table(pa.Table.from_pylist([row],schema=pa.schema(fields)),out/'ids.parquet')
def schema_rows(fields,trail=(),ids=()):
 for f in fields:
  m=f.metadata or {};fid=int(m[b'PARQUET:field_id']) if b'PARQUET:field_id' in m else None
  p=trail+(f.name,);q=ids+(fid,)
  if pa.types.is_struct(f.type):yield from schema_rows(f.type,p,q)
  else:yield dict(path=p,ids=q)
for p in sorted(src.rglob('*.parquet'))+[out/'ids.parquet']:
 file=pq.ParquetFile(p);b=p.read_bytes()
 # Arrow schema metadata can preserve an application field ID that its
 # Parquet writer does not serialize, notably negative IDs. Use the physical
 # Parquet schema display (which marks absent IDs as -1) for this bounded
 # struct-only case set, and cross-check path names against Arrow fields.
 display=[];stack=[]
 for line in str(file.schema).splitlines():
  m=re.match(r'^([ ]*)(?:required|optional|repeated) (.+?) field_id=(-?\d+) ([^ ;{]+)',line)
  if not m:continue
  indent,typ,fid,name=m.groups();depth=len(indent)//2
  if depth==0:continue
  stack=stack[:depth-1]
  idv=None if int(fid)==-1 else int(fid)
  if typ=='group':stack.append((name,idv))
  else:display.append(dict(path=[x[0] for x in stack]+[name],ids=[x[1] for x in stack]+[idv]))
 logical=list(schema_rows(file.schema_arrow))
 assert [list(x['path']) for x in logical]==[x['path'] for x in display],p
 print(json.dumps(dict(path=str(p.relative_to(root)) if p.is_relative_to(root) else str(p),sha256=hashlib.sha256(b).hexdigest(),bytes=len(b),rows=file.metadata.num_rows,columns=display),sort_keys=True))
