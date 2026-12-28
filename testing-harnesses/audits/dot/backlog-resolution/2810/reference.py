"""Actual aligned source catalog version edits: stable source identities for page sharing."""
from pathlib import Path
import hashlib,itertools,json,math,struct,sys,time
import h5py,numpy as np,zarr,fsspec
sha=lambda b:hashlib.sha256(b).hexdigest()
src=Path(sys.argv[1]).resolve();out=Path(sys.argv[2]).resolve();out.mkdir(exist_ok=True)
base=json.loads((src/'catalog.json').read_bytes())['refs'];meta=json.loads(base['.zarray'])
names=sorted({v[0] for k,v in base.items() if not k.startswith('.')})
actual={n:(src/n).read_bytes() for n in names}
sources={n:dict(sha=sha(b),size=len(b)) for n,b in actual.items()}
with h5py.File('/tmp/zs-resume/studies/2343/fixtures/latest.h5','r') as f:x=f['air'][:]
def u(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return bytes(b)
def zz(x):return 2*x if x>=0 else -2*x-1
def unzz(x):return x//2 if x%2==0 else -(x//2)-1
def rec(b,at):
 x=0
 for shift in range(0,70,7):
  assert at<len(b);q=b[at];at+=1
  if shift==63:assert q<=1
  x|=(q&127)<<shift
  if q<128:return x,at
 raise ValueError('integer')
def page(rows):
 p=bytearray();prev={}
 for sid,g in itertools.groupby(rows,key=lambda r:r[0]):
  run=list(g);p+=u(sid)+u(len(run))
  for _,off,n in run:p+=u(zz(off-prev.get(sid,0)))+u(n);prev[sid]=off
 return bytes(p)
def parse(p,table,count):
 at=0;prev={};rows=[]
 while at<len(p):
  sid,at=rec(p,at);n,at=rec(p,at)
  assert sid<len(table) and 0<n<=count-len(rows)
  for _ in range(n):
   d,at=rec(p,at);size,at=rec(p,at);off=prev.get(sid,0)+unzz(d)
   assert 0<=off<=len(actual[table[sid]])-size and size>0
   prev[sid]=off;rows.append((table[sid],off,size))
 assert at==len(p) and len(rows)==count
 return rows
def keys(refs):
 m=json.loads(refs['.zarray']);grid=[math.ceil(a/b) for a,b in zip(m['shape'],m['chunks'])]
 return ['.'.join(map(str,c)) for c in itertools.product(*(range(n) for n in grid))]
# Real source2 has exact same 728-row geometry as source1; replace only that time interval.
rep=dict(base)
for t in range(91,182):
 for y in range(5):
  for z in range(11):rep[f'{t}.{y}.{z}']=base[f'{t+91}.{y}.{z}']
# Append source0 once in a new virtual time band; underlying source object remains immutable.
append=dict(base);m=dict(meta);m['shape']=list(m['shape']);m['shape'][0]+=728;append['.zarray']=json.dumps(m,separators=(',',':'))
for t in range(365,456):
 for y in range(5):
  for z in range(11):append[f'{t}.{y}.{z}']=base[f'{t-365}.{y}.{z}']
expectedRep=x.copy();expectedRep[728:1456]=x[1456:2184]
expectedAppend=np.concatenate([x,x[:728]],axis=0)
def external(label,refs,expected):
 # Explicit local fixture paths only, never resolve catalog-supplied arbitrary names.
 rr=dict(refs)
 for k,v in rr.items():
  if not k.startswith('.'):
   name,off,n=v;assert name in actual;rr[k]=[str(src/name),off,n]
 fs=fsspec.filesystem('reference',fo={'version':1,'refs':rr})
 store=zarr.storage.FsspecStore.from_mapper(fs.get_mapper(''),read_only=True)
 t=time.monotonic_ns();a=zarr.open_array(store=store,mode='r',zarr_format=2);got=a[:]
 assert np.array_equal(got,expected)
 print(json.dumps(dict(kind='actual_external',view=label,shape=got.shape,array_sha=sha(got.tobytes()),ns=time.monotonic_ns()-t)))
external('replacement',rep,expectedRep)
external('append',append,expectedAppend)
variants={'base':base,'replacement':rep,'append':append}
basePageOrder={}
for stride in (64,256,1024):
 for mode in ('active-reindex','stable-source-ordinal'):
  oldPages=None
  for label,refs in variants.items():
   ks=keys(refs);used=sorted({refs[k][0] for k in ks})
   table=names if mode=='stable-source-ordinal' else used
   ids={name:i for i,name in enumerate(table)}
   rows=[(ids[refs[k][0]],refs[k][1],refs[k][2]) for k in ks]
   pages=[page(rows[i:i+stride]) for i in range(0,len(rows),stride)]
   restored=[r for i,p in enumerate(pages) for r in parse(p,table,min(stride,len(rows)-i*stride))]
   assert restored==[tuple(refs[k]) for k in ks]
   # Table contains actual SHA/size; used-source bitset separately commits what is live.
   usedMask=sum(1<<ids[n] for n in used)
   rootMeta=json.dumps(dict(meta={k:refs[k] for k in ('.zarray','.zattrs')},table=[(n,sources[n]) for n in table],usedMask=usedMask,stride=stride),sort_keys=True,separators=(',',':')).encode()
   directory=b''.join(bytes.fromhex(sha(p))+struct.pack('<II',len(p),min(stride,len(rows)-i*stride)) for i,p in enumerate(pages))
   root=rowRoot=sha(rootMeta+directory)
   current={sha(p):p for p in pages}
   if label=='base':
    oldPages=current;basePageOrder[(stride,mode)]=[sha(p) for p in pages];continue
   reused=sum(len(p) for h,p in current.items() if h in oldPages)
   written=sum(len(p) for h,p in current.items() if h not in oldPages)
   matches=sum(1 for i,p in enumerate(pages) if i<len(basePageOrder[(stride,mode)]) and sha(p)==basePageOrder[(stride,mode)][i]) if (stride,mode) in basePageOrder else 0
   print(json.dumps(dict(kind='serialized_reference',mode=mode,stride=stride,view=label,rows=len(rows),pages=len(pages),unique_page_bytes=sum(map(len,current.values())),reused_page_bytes=reused,new_page_bytes=written,root_metadata_directory_bytes=len(rootMeta)+len(directory),same_position_pages=matches,table=len(table),used=len(used),root_sha=root)))
