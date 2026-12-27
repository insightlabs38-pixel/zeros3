"""Compact experimental transport plan, not a native archive format."""
import hashlib,json,pathlib,tempfile,struct
import numpy as np,zarr
d=pathlib.Path(__file__).parent
def sha(b):return hashlib.sha256(b).digest()
def files(p):return {str(f.relative_to(p)):f.read_bytes() for f in p.rglob('*') if f.is_file()}
def uv(n):
 assert n>=0
 b=bytearray()
 while n>=128:b.append(n&127|128);n>>=7
 b.append(n);return bytes(b)
def st(s):
 b=s.encode();return uv(len(b))+b
def root(fs):
 h=hashlib.sha256(b'Z3AR-source-v1\0')
 for p,b in sorted(fs.items()):h.update(st(p));h.update(uv(len(b)));h.update(sha(b))
 return h.digest()
def pack(old,new,plan,perpiece):
 refs=sorted({r['source'] for f in plan['files'].values() for r in f['ranges'] if 'source'in r})
 ids={p:i for i,p in enumerate(refs)}
 out=bytearray(b'Z3AR1'+bytes([perpiece])+root(old));out.extend(uv(len(refs)))
 for p in refs:out.extend(st(p))
 deletion=sorted(plan.get('deleted',[]));out.extend(uv(len(deletion)))
 for p in deletion:out.extend(st(p))
 out.extend(uv(len(plan['files'])))
 literal=0
 for p,f in sorted(plan['files'].items()):
  b=new[p];out.extend(st(p)+uv(f['bytes'])+bytes.fromhex(f['sha256'])+uv(len(f['ranges'])))
  at=0
  for r in f['ranges']:
   assert r['offset']==at
   if 'source'in r:
    n=r['length'];out.extend(b'\x01'+uv(n)+uv(ids[r['source']])+uv(r['source_offset']))
    if perpiece:out.extend(bytes.fromhex(r['sha256']))
   else:
    n=r['literal'];out.extend(b'\x00'+uv(n)+b[at:at+n]);literal+=n
   at+=n
  assert at==len(b)
 return bytes(out),literal
def unpack(w,old):
 at=0
 def take(n):
  nonlocal at
  assert 0<=n<=len(w)-at
  x=w[at:at+n];at+=n;return x
 def u():
  x=0
  for i in range(10):
   v=take(1)[0];x|=(v&127)<<(7*i)
   if v<128:return x
  raise ValueError('varint')
 def s():return take(u()).decode()
 assert take(5)==b'Z3AR1';per=take(1)[0];assert per in(0,1)
 assert take(32)==root(old)
 refs=[s()for _ in range(u())];assert refs==sorted(set(refs))
 deleted=[s()for _ in range(u())];assert deleted==sorted(set(deleted))
 new={}
 for _ in range(u()):
  p=s();n=u();wanted=take(32);b=bytearray()
  for _ in range(u()):
   typ=take(1)[0];k=u();assert k<=n-len(b)
   if typ==0:v=take(k)
   elif typ==1:
    src=refs[u()];offset=u();v=old[src][offset:offset+k];assert len(v)==k
    if per:assert sha(v)==take(32)
   else:raise ValueError('unknown range')
   b.extend(v)
  assert len(b)==n and sha(b)==wanted and p not in new;new[p]=bytes(b)
 assert at==len(w) and sorted(old.keys()-new.keys())==deleted
 return new
a=pathlib.Path('/tmp/zs-resume/studies/2193');b=pathlib.Path('/tmp/zs-resume/studies/2196')
base=pathlib.Path('/tmp/zs-resume/studies/2011/data/t5-zstd-base')
cases=[]
for name in ('same-layout-edit','split-same','wide-start-edit','wide-start-other-level','wide-start-same'):
 target=a/'data'/name
 if name=='same-layout-edit':target=base.parent/'t5-zstd-edit'
 cases.append((name,base,target,a/(name+'-coordinate.json')))
for name in ('t5','weather'):cases.append((name+'-shift',b/'data'/(name+'-old'),b/'data'/(name+'-new'),b/(name+'-shift-aware.json')))
results=[]
for name,oldp,newp,p in cases:
 old,new=files(oldp),files(newp);plan=json.loads(p.read_text());row={'name':name,'source_root':root(old).hex(),'target_root':root(new).hex(),'json_plan':len(json.dumps(plan['files'],separators=(',',':'))),'whole':sum(map(len,new.values()))}
 for mode in (True,False):
  wire,literal=pack(old,new,plan,mode);got=unpack(wire,old);assert got==new
  with tempfile.TemporaryDirectory(dir=d)as td:
   td=pathlib.Path(td)
   for f,v in got.items():
    dst=td/f;dst.parent.mkdir(parents=True,exist_ok=True);dst.write_bytes(v)
   assert sha(np.asarray(zarr.open_array(str(td),mode='r')[:]).tobytes()).hex()==plan['logical_sha256']
  key='piece_sha' if mode else 'whole_sha';row[key]={'wire':len(wire),'literal':literal,'metadata':len(wire)-literal,'wire_sha256':sha(wire).hex()}
  # Preserve wire metadata and source proof in reproducible code; avoid duplicating literal bytes in Git.
 results.append(row);print(row,flush=True)
(d/'results.json').write_text(json.dumps(results,indent=1)+'\n')
