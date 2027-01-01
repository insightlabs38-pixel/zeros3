"""Test-only immutable nested page cost, native 5130 evaluates per-row placement."""
import gzip,json,collections,struct,hashlib,zlib,pathlib,random,time
ROOT=pathlib.Path(__file__).resolve().parents[2]
p=ROOT/'fixtures/pypi4979/events.jsonl.gz'
assert hashlib.sha256(p.read_bytes()).hexdigest()=='f04870220dda2b97d2489ac914d9614429a93c25c724f8ecc7adb340a71f50c4'
g=collections.defaultdict(list)
with gzip.open(p,'rt') as f:
 for l in f:
  r=json.loads(l);g[r['project'],r['t']//86400000000].append(r)
original=[list(v[i:i+256]) for _,v in sorted(g.items()) for i in range(0,len(v),256)]
assert len(original)==3531 and sum(map(len,original))==21559
def uv(x):
 out=bytearray()
 while x>=128:out.append(x%128+128);x//=128
 out.append(x);return bytes(out)
def field(b):return uv(len(b))+b
def cols(rows):
 return [b'\x02'+uv(len(rows)),b''.join(field(x['id'].encode()) for x in rows),b''.join(field(x['filename'].encode()) for x in rows),b''.join(struct.pack('<Q',x['v']) for x in rows),b''.join(struct.pack('<q',x['t']) for x in rows),b''.join(field(x['sha256'].encode()) for x in rows)]
def get_uv(b,j):
 n=shift=0
 while j<len(b) and shift<=63:
  x=b[j];j+=1;n|=(x&127)<<shift
  if x<128:return n,j
  shift+=7
 raise ValueError('length')
def fields(b,n):
 j=0;out=[]
 for _ in range(n):
  k,j=get_uv(b,j);assert j+k<=len(b);out.append(b[j:j+k]);j+=k
 assert j==len(b);return out
def pg_rows(q):return b''.join(field(b'NR1'+b''.join(map(field,x))) for x in q)
def pg_col(q,c):return b''.join(field(x[c]) for x in q)
def verify_page(raw,q,col):
 v=fields(raw,len(q))
 if col==-1:
  for i,b in enumerate(v):assert b[:3]==b'NR1' and fields(b[3:],6)==q[i]
 else:
  assert v==[x[col] for x in q]
def inventory(rows,width,mode):
 ref={};allp={};raw={};expected=[cols(r) for r in rows]
 for start in range(0,len(rows),width):
  q=expected[start:start+width]
  for c in range(6) if mode=='vertical' else [-1]:
   b=pg_col(q,c) if c>=0 else pg_rows(q)
   z=zlib.compress(b,3);k=hashlib.sha256(z).hexdigest()
   assert zlib.decompress(z)==b;verify_page(zlib.decompress(z),q,c)
   ref[start,c]=k;allp[k]=z;raw[k]=len(b)
 return ref,allp,raw
def coalesce(ref,queries,width,mode):
 selected=set()
 for start,end in queries:
  for i in range(start//width*width,end,width):
   for c in [0,3] if mode=='vertical' else [-1]:selected.add(ref[i,c])
 return selected
rows=list(original)
rng=random.Random(5132)
q=[[(0,len(rows))],[(i,i+1) for i in rng.sample(range(len(rows)),256)],[(i,min(i+16,len(rows))) for i in rng.sample(range(len(rows)),64)]]
states={}
for ph in range(3):
 if ph:
  count=[0,20,1024][ph]
  for i in range(count):
   j=(i*83+19)%len(rows);r=list(rows[j]);r[0]=dict(r[0],v=original[(j+13)%len(rows)][0]['v']);rows[j]=r
 for w in [1,16,64,256]:
  for mode in ['row','vertical']:
   t=time.perf_counter();ref,pages,raw=inventory(rows,w,mode)
   prev=states.setdefault((w,mode),set());new=set(pages)-prev
   costs=[]
   for mix in q:
    union=coalesce(ref,mix,w,mode)
    # Isolated random/range queries each pay its complete touched pages;
    # the union metric prices an ideal reuse cache separately.
    isolated=[coalesce(ref,[x],w,mode) for x in mix]
    costs.append(dict(union_bytes=sum(len(pages[k]) for k in union),isolated_bytes=sum(len(pages[k]) for u in isolated for k in u),union_raw=sum(raw[k] for k in union),unique_pages=len(union)))
   # directory tax modeled as 32-byte hash per logical location; no native filesystem claim.
   print(json.dumps(dict(phase=ph,width=w,mode=mode,logical_references=len(ref),unique_pages=len(pages),directory_hash_bytes=32*len(ref),live_encoded=sum(map(len,pages.values())),introduced_encoded=sum(len(pages[k]) for k in new),introduced_pages=len(new),query_cost=costs,wall_s=time.perf_counter()-t)),flush=True)
   prev.update(pages)
