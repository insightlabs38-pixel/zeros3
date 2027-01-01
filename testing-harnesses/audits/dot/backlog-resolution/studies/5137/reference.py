"""Actual source-derived stable numeric key partitions vs shifting row rank."""
import gzip,json,struct,hashlib,zlib,pathlib,random,time
R=pathlib.Path(__file__).resolve().parents[2];p=R/'fixtures/pypi4979/events.jsonl.gz'
assert hashlib.sha256(p.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
with gzip.open(p,'rt') as f:raw=[json.loads(l) for l in f]
assert len(raw)==21559
base={i*4:(x['v'],x['t'],bytes.fromhex(x['id'])) for i,x in enumerate(raw)}
def encode(rows):return b''.join(struct.pack('<QQq',k,v,t)+h for k,(v,t,h) in rows)
def decode(b):
 assert len(b)%56==0
 return [(k,(v,t,b[i+24:i+56])) for i in range(0,len(b),56) for k,v,t in [struct.unpack_from('<QQq',b,i)]]
def inventory(d,w,stable):
 parts={}
 for n,p in enumerate(sorted(d.items())):
  g=p[0]//(w*4) if stable else n//w
  parts.setdefault(g,[]).append(p)
 out={};reconstruction=[]
 for k,v in sorted(parts.items()):
  b=encode(v);z=zlib.compress(b,3);h=hashlib.sha256(z).hexdigest();assert decode(zlib.decompress(z))==v
  out[k]=(h,len(z),len(v));reconstruction.extend(decode(zlib.decompress(z)))
 assert reconstruction==sorted(d.items())
 return out
states={};d=base.copy();rand=random.Random(5137)
for ph in range(5):
 if ph==1: # separate early deletions and later insertions, stable keys remain.
  for i in range(20):
   k=(17+i*23)*4;del d[k];j=18000+i*31;d[j*4+1]=base[(j-100)*4]
 elif ph==2: # dispersed selected-value updates, identities unchanged
  for k in rand.sample(sorted(d),1024):
   v,t,h=d[k];d[k]=(base[(k//4+11)%len(base)*4][0],t,h)
 elif ph==3: # real-value appended rows
  for i in range(1024):d[(len(raw)+i)*4]=base[(i*17%len(raw))*4]
 elif ph==4: # remove a contiguous key band, and keep explicit sparse high keys
  for k in list(d):
   if 8192*4<=k<10240*4:del d[k]
  for i in range(20):d[(len(raw)+4096+i*4096)*4]=base[(i*51%len(raw))*4]
 for w in [512,2048,8192]:
  for stable in [False,True]:
   st=time.perf_counter();out=inventory(d,w,stable);prev,ever=states.get((w,stable),({},set()))
   size=sum(t[1] for t in out.values());new=sum(t[1] for t in out.values() if t[0] not in ever)
   changed=sum(1 for k,v in out.items() if prev.get(k)!=v)
   removed=len(set(prev)-set(out));newunique=len({t[0] for t in out.values()}-ever)
   states[w,stable]=(out,ever|{t[0] for t in out.values()})
   print(json.dumps(dict(phase=ph,width=w,stable=stable,rows=len(d),groups=len(out),new_unique_pages=newunique,changed_locations=changed,removed_locations=removed,exact_encoded=size,new_encoded=new,dir_hash_bytes=32*len(out),min_group=min(x[2] for x in out.values()),max_group=max(x[2] for x in out.values()),wall_s=time.perf_counter()-st)),flush=True)
