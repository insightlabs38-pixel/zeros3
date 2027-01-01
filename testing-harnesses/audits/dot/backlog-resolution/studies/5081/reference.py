from pathlib import Path
import os,json,gzip,base64,collections,bisect,hashlib,sys
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'5076'))
from decoder import metadata,value
root=Path('/tmp/zs-variant5081');root.mkdir(exist_ok=True)
pairs=Path('/tmp/zs-variant5077/pairs.jsonl.gz')
data=root/'raw-values.bin';manifest=[]
with gzip.open(pairs,'rt') as f,data.open('wb') as w:
 for l in f:
  r=json.loads(l);b=base64.b64decode(r['value']);r['offset']=w.tell();r['length']=len(b);w.write(b);r.pop('value');manifest.append(r)
class Counted:
 def __init__(self,fd):self.fd=fd;self.bytes=0;self.calls=0
 def read(self,base,n):
  if n<0:raise ValueError('negative read')
  b=os.pread(self.fd,n,base);assert len(b)==n
  self.bytes+=n;self.calls+=1;return b
def norm(x):
 if isinstance(x,dict):return {k:norm(v) for k,v in x.items() if not (x.get('t')=='float' and k=='v')}
 if isinstance(x,list):return [norm(q) for q in x]
 return x
MISSING=object()
def select(r,base,n,keys,path,counts):
 if not path:
  b=r.read(base,n);s=dict(nodes=0,max_depth=0,noncanonical_object_order=0,nonmonotonic_object=0,nonmonotonic_array=0);return norm(value(b,keys,s))
 h=r.read(base,1)[0];typ=h&3;tag=h>>2;w=(tag&3)+1;nw=4 if tag&(16 if typ==2 else 4) else 1
 if typ not in (2,3):return MISSING
 c=int.from_bytes(r.read(base+1,nw),'little')
 iw=((tag>>2)&3)+1 if typ==2 else 0
 extent=(iw+w)*c+w
 assert 1+nw+extent<=n
 buf=r.read(base+1+nw,extent);p=0
 if typ==2:
  ids=[int.from_bytes(buf[i*iw:(i+1)*iw],'little') for i in range(c)];p=c*iw
  names=[keys[i] for i in ids];assert len(set(names))==len(names)
  if not isinstance(path[0],str):return MISSING
  if all(a.encode()<b.encode() for a,b in zip(names,names[1:])):
   bs=[x.encode() for x in names];j=bisect.bisect_left(bs,path[0].encode());counts['binary_selector']+=1
   if j==c or names[j]!=path[0]:return MISSING
  else:
   counts['linear_producer_order']+=1
   if path[0] not in names:return MISSING
   j=names.index(path[0])
 else:
  if not isinstance(path[0],int) or not 0<=path[0]<c:return MISSING
  j=path[0]
 off=[int.from_bytes(buf[p+i*w:p+(i+1)*w],'little') for i in range(c+1)]
 total=off[-1];assert total==n-(1+nw+extent)
 assert c>0 and min(off[:-1])==0 and len(set(off[:-1]))==c and all(0<=x<total for x in off[:-1])
 x=off[j]
 # Object and array physical positions need not be ordered by logical index.
 z=min(b for b in off if b>x)
 return select(r,base+1+nw+extent+x,z-x,keys,path[1:],counts)
def expected(v,path):
 for k in path:
  if isinstance(k,str) and v['t']=='object' and k in v['v']:v=v['v'][k]
  elif isinstance(k,int) and v['t']=='array' and 0<=k<len(v['v']):v=v['v'][k]
  else:return MISSING
 return v
def paths(v):
 if v['t']=='object':
  keys=list(v['v']);out=[[k] for k in keys[:1]+keys[-1:] if keys]+[['__not_a_field_5081__']]
  if keys:
   k=keys[0]
   if v['v'][k]['t'] in ('object','array'):out.extend([[k]+q for q in paths(v['v'][k])[:2]])
  return out
 if v['t']=='array':
  n=len(v['v']);out=[[0],[n-1]] if n else []
  out.append([n]);return out
 return []
fd=os.open(data,os.O_RDONLY);counts=collections.defaultdict(collections.Counter);qall=0
try:
 for x in manifest:
  keys=metadata(base64.b64decode(x['metadata']));meta=len(base64.b64decode(x['metadata']))
  # Reference directory checks only; caller's prior full value proof supplied
  # by actual 5076/5077. No claim of independently checking unvisited children.
  for path in paths(x['expected']):
   r=Counted(fd);s=collections.Counter();got=select(r,x['offset'],x['length'],keys,path,s);want=expected(x['expected'],path)
   assert (got is MISSING and want is MISSING) or got==want,(x['source'],x['path'],path)
   c=counts[x['source']];c['queries']+=1;c['whole_bytes']+=meta+x['length'];c['logical_cold_bytes']+=meta+r.bytes;c['logical_warm_metadata_bytes']+=r.bytes;c['pread_calls']+=r.calls;c.update(s);qall+=1
   if x['length']>64000 and path==['a']:print(json.dumps(dict(kind='large_holdout',source=x['source'],row=x['path'][1],value_bytes=x['length'],metadata_bytes=meta,selected_logical_bytes=r.bytes,pread_calls=r.calls,exact=True),sort_keys=True))
finally:os.close(fd)
for f,c in counts.items():print(json.dumps(dict(kind='source',source=f,**c),sort_keys=True))
print(json.dumps(dict(kind='overall',queries=qall,raw_spool_bytes=data.stat().st_size,sha256=hashlib.sha256(data.read_bytes()).hexdigest()),sort_keys=True))
