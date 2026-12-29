"""Independent actual ALP physical vector/row scope oracles from derived NOAA table."""
import json,pathlib,sys,struct,hashlib,collections
import pyarrow as pa,pyarrow.parquet as pq
from fastparquet import cencoding
sha=lambda b:hashlib.sha256(b).hexdigest()
root=pathlib.Path(__file__).resolve().parent.parent/'3947'
r=json.loads((root/'out/result.json').read_text())
t=pq.read_table(root/'out/observations-derived.parquet')
cols=[c.to_pylist()for c in t.columns];width=[4 if pa.types.is_float32(k)else 8 for k in t.schema.types]
out=[]
for file in r['files']:
 if file['encoding']!='alp'or file['codec']!='uncompressed':continue
 raw=(pathlib.Path(sys.argv[1])/file['file']).read_bytes();assert sha(raw)==file['sha']
 ords=collections.Counter()
 for p in file['pages']:
  g,c=p['g'],p['c'];ordinal=ords[g,c];ords[g,c]+=1
  q=raw[p['offset']:p['offset']+p['length']];assert sha(q)==p['sha']
  h=cencoding.ThriftObject.from_buffer(q,'PageHeader');hb=h.to_bytes();assert q.startswith(hb)
  data=q[len(hb):]
  # All columns declared optional. Definition-level stream extent prefix is V1 little-endian.
  assert len(data)>=4
  d=struct.unpack_from('<I',data)[0];a=4+d
  base=g*file['group'];idx=[i for i in range(p['start'],p['end'])if cols[c][base+i]is not None]
  if not idx:
   out.append(dict(file=file['file'],g=g,c=c,page=ordinal,vector=0,width=width[c],nonnull=0,rows=0))
   continue
  assert len(data)>=a+7
  vers,flags,lg,n=struct.unpack_from('<BBBi',data,a);assert vers==flags==0 and 3<=lg<=15 and n==len(idx)
  vsize=1<<lg;count=(n+vsize-1)//vsize;starts=struct.unpack_from('<'+'I'*count,data,a+7);assert starts[0]==count*4
  for v in sorted({0,count//2,count-1}):
   start=a+7+starts[v];end=a+7+starts[v+1]if v+1<count else len(data);assert 0<start<end<=len(data)
   indexes=idx[v*vsize:(v+1)*vsize]
   fmt='<f'if width[c]==4 else '<d'
   values=b''.join(struct.pack(fmt,cols[c][base+i])for i in indexes)
   out.append(dict(file=file['file'],g=g,c=c,page=ordinal,vector=v,width=width[c],nonnull=n,rows=len(indexes),row_sha=sha(b''.join(struct.pack('<Q',i)for i in indexes)),value_sha=sha(values),vector_offset=p['offset']+len(hb)+start,vector_bytes=end-start))
print(json.dumps(out,sort_keys=True,separators=(',',':')))
