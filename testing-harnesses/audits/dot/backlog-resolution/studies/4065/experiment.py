import pathlib,sys,json,hashlib,collections,struct,importlib.util
import pyorc,pyarrow.orc as orc,pyarrow as pa,pyarrow.parquet as pq
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('norm4058',base/'4058/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);j=m.j

def snappy_recipe(raw,plain):
 decoded,p=m.uv(raw,0);assert decoded==len(plain);prefix=raw[:p];q=0;recipe=bytearray(m.varint(len(prefix))+prefix)
 while p<len(raw):
  start=p;tag=raw[p];p+=1;kind=tag&3
  if kind==0:
   ln=tag>>2
   if ln>=60:
    n=ln-59;assert p+n<=len(raw);ln=int.from_bytes(raw[p:p+n],'little');p+=n
   ln+=1;header=raw[start:p];literal,p=m.take(raw,p,ln);assert literal==plain[q:q+ln];q+=ln
  else:
   if kind==1:ln=4+((tag>>2)&7);n=1;off=((tag&0xe0)<<3)|raw[p]
   elif kind==2:ln=(tag>>2)+1;n=2;off=int.from_bytes(raw[p:p+2],'little')
   else:ln=(tag>>2)+1;n=4;off=int.from_bytes(raw[p:p+4],'little')
   assert p+n<=len(raw)and 0<off<=q and q+ln<=len(plain);assert plain[q:q+ln]==plain[q-off:q-off+ln];p+=n;header=raw[start:p];q+=ln
  recipe.extend(m.varint(len(header)));recipe.extend(header)
 assert q==len(plain);return bytes(recipe)

def snappy_replay(recipe,plain):
 p=q=0;n,p=m.uv(recipe,p);prefix,p=m.take(recipe,p,n);decoded,k=m.uv(prefix,0);assert k==len(prefix)and decoded==len(plain);out=bytearray(prefix)
 while p<len(recipe):
  n,p=m.uv(recipe,p);h,p=m.take(recipe,p,n);tag=h[0];kind=tag&3;out.extend(h)
  if kind==0:
   ln=tag>>2
   if ln>=60:assert len(h)==1+ln-59;ln=int.from_bytes(h[1:],'little')
   else:assert len(h)==1
   ln+=1;out.extend(plain[q:q+ln])
  elif kind==1:assert len(h)==2;ln=4+((tag>>2)&7)
  elif kind==2:assert len(h)==3;ln=(tag>>2)+1
  else:assert len(h)==5;ln=(tag>>2)+1
  q+=ln;assert q<=len(plain)
 assert q==len(plain);return bytes(out)

def blocks(raw,kind,block):
 if kind==0:return raw,[(2,len(raw),b'')]
 p=0;data=bytearray();records=[]
 while p<len(raw):
  h=int.from_bytes(raw[p:p+3],'little');p+=3;n=h>>1;b,p=m.take(raw,p,n)
  if h&1:plain=b;recipe=b'';tag=1
  else:plain,_,_=j.decode(h.to_bytes(3,'little')+b,kind,block);recipe=snappy_recipe(b,plain);assert snappy_replay(recipe,plain)==b;tag=0
  data.extend(plain);records.append((tag,len(plain),recipe))
 return bytes(data),records

def stream(desc,columns):
 c,p=m.uv(desc,0);offset,p=m.uv(desc,p);n,p=m.uv(desc,p);out=bytearray();v=columns[c]
 for _ in range(n):
  tag=desc[p];p+=1;ln,p=m.uv(desc,p);rn,p=m.uv(desc,p);recipe,p=m.take(desc,p,rn);plain,offset=m.take(v,offset,ln)
  if tag==2:assert rn==0;out.extend(plain);continue
  body=plain if tag==1 else snappy_replay(recipe,plain);out.extend((len(body)*2+tag).to_bytes(3,'little'));out.extend(body)
 assert p==len(desc);return bytes(out)

def encode(c,off,records):
 out=bytearray(m.varint(c)+m.varint(off)+m.varint(len(records)))
 for tag,n,r in records:out.extend(bytes([tag])+m.varint(n)+m.varint(len(r))+r)
 return bytes(out)

def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);t=pq.read_table(base/'3947/out/observations-derived.parquet').slice(0,50000);names=t.column_names;schema='struct<'+','.join(f'{n}:'+('float'if pa.types.is_float32(t.schema.field(n).type)else 'double')for n in names)+'>';rows=[tuple(v[n]for n in names)for v in t.to_pylist()]
 for codec,kind in [('raw',pyorc.CompressionKind.NONE),('snappy',pyorc.CompressionKind.SNAPPY)]:
  for stride in (0,4096):
   p=root/f'{codec}-{stride}.orc'
   with p.open('wb')as fd:
    with pyorc.Writer(fd,schema,row_index_stride=stride,compression=kind,compression_block_size=65536,stripe_size=262144)as w:w.writerows(rows)
   assert orc.ORCFile(p).read().equals(t)
   with p.open('rb')as fd:assert list(pyorc.Reader(fd))==rows
 columns={};source_raw=[];opaque=[];recipes=[];result=[]
 for path in sorted(root.glob('*.orc')):
  b=path.read_bytes();source_raw.append(b);info=j.inspect(path);ranges=[];current=collections.defaultdict(bytearray);counts=collections.Counter()
  for st in info['stripes']:
   for k,c,off,n,*_ in st['streams']:
    if k!=1 or c==0 or n==0:continue
    plain,rs=blocks(b[off:off+n],info['compression'],info['compressionBlock']);start=len(current[c]);current[c].extend(plain);desc=encode(c,start,rs);ranges.append((off,n,desc));counts['rawData']+=n;counts['recipeBytes']+=len(desc);counts['compressedBlocks']+=sum(r[0]==0 for r in rs)
  for c,v in current.items():
   if c in columns:assert columns[c]==v
   else:columns[c]=bytes(v)
  out=bytearray();p=0;manifest=bytearray(m.varint(len(ranges)))
  for off,n,desc in sorted(ranges):
   assert off>=p;gap=b[p:off];opaque.append(gap);recipes.append(desc);manifest.extend(m.varint(len(gap))+m.varint(len(desc)));out.extend(gap);q=stream(desc,columns);assert q==b[off:off+n];out.extend(q);p=off+n
  gap=b[p:];opaque.append(gap);recipes.append(bytes(manifest)+m.varint(len(gap)));out.extend(gap);assert bytes(out)==b
  result.append({'file':path.name,'sha':j.m.sha(b),'bytes':len(b),'codec':info['compression'],**counts})
 arms=[]
 for size in (4096,16384,65536):
  raw,rn=m.chunk_cost(source_raw,size);o,on=m.chunk_cost(opaque,size);r,rrn=m.chunk_cost(recipes,size);c,cn=m.chunk_cost(columns.values(),size);arms.append({'chunkBytes':size,'rawFixedPayload':raw,'rawChunks':rn,'normalizedFixedPayload':o+r+c,'normalizedChunks':on+rrn+cn,'opaque':o,'recipe':r,'shared':c})
 print(json.dumps({'files':result,'rawTotal':sum(map(len,source_raw)),'normalizedColumns':{str(c):{'bytes':len(v),'sha':j.m.sha(v)}for c,v in columns.items()},'normalizedNoOpaqueDedup':sum(map(len,opaque))+sum(map(len,recipes))+sum(map(len,columns.values())),'arms':arms},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
