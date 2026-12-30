"""Exact complete original-wire carrier economics on equivalence-proven weather variants."""
import pathlib,sys,json,hashlib,struct,zlib,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
s=pathlib.Path('studies/4382/reference.py').read_text();exec(s[s.index('def emit('):s.index('def parse(')])
def pack(b):return struct.pack('>Q',len(b))+b
class Reader:
 def __init__(self,b):self.b=b;self.i=0
 def take(self):n=struct.unpack_from('>Q',self.b,self.i)[0];self.i+=8;b=self.b[self.i:self.i+n];self.i+=n;assert len(b)==n;return b
def external(b):
 g=e.codes_new_from_message(b)
 try:return np.asarray(e.codes_get_array(g,'values'),dtype='>f8').tobytes()
 finally:e.codes_release(g)
def construct(prefix,suffix,meta,desc,raw):
 v=np.frombuffer(raw,dtype='>f8').astype(np.float64);assert sha(raw)==meta['fullValueSHA'];bo,bn=meta['bitmapOffset'],meta['bitmapLength']
 if bo>=0:
  m=np.unpackbits(np.frombuffer(prefix[bo+6:bo+bn],dtype=np.uint8))[:len(v)].astype(bool);assert sha(m.astype(np.uint8).tobytes())==meta['bitmapSHA'];v=v[m]
 assert len(v)==meta['points']
 ref,E,D=meta['ref'],meta['binary'],meta['decimal'];factor=10.0**(-D)
 width=meta.get('width')
 if width==0:x=np.zeros(len(v),dtype=np.uint64)
 else:
  est=np.rint(np.ldexp(v/factor-ref,-E));assert np.all(est>=0)&np.all(est<=0xffffffff);x=est.astype(np.uint64)
 assert sha(x.astype('>u4').tobytes())==meta['codeSHA'];assert sha((np.full(len(v),ref,dtype=np.float64) if width==0 else (np.ldexp(x.astype(np.float64),E)+ref)*factor).astype('>f8').tobytes())==meta['valueSHA']
 if width is not None:z=np.packbits(emit(x,width)).tobytes()
 else:
  ng=meta['groups'];order=meta['order'];pre=(order+1)*meta['extra'] if order else 0;bits=np.unpackbits(np.frombuffer(desc,dtype=np.uint8));pos=pre*8
  def take(n,w):
   nonlocal pos
   k=n*w;assert pos+k<=len(bits)
   a=(bits[pos:pos+k].reshape(n,w).astype(np.uint64)@(np.uint64(1)<<np.arange(w-1,-1,-1,dtype=np.uint64))) if w else np.zeros(n,dtype=np.uint64);pos+=k;return a
  def align():
   nonlocal pos
   k=(-pos)%8;assert not np.any(bits[pos:pos+k]);pos+=k
  refs=take(ng,meta['refBits']);align();ws=take(ng,meta['widthBits'])+meta['widthRef'];align();ls=take(ng,meta['lengthBits'])*meta['lengthInc']+meta['lengthRef'];ls[-1]=meta['lastLength'];align();assert pos==len(desc)*8
  stored=x.astype(np.int64).copy()
  if order:
   if order==1:stored[1:]=np.diff(stored)-meta['minimum']
   else:stored[2:]=np.diff(stored,n=2)-meta['minimum']
   stored[:order]=meta['dummy']
  at=0;parts=[]
  for gr,w,n in zip(refs,ws,ls):
   gr,w,n=int(gr),int(w),int(n);vals=stored[at:at+n]-gr;assert np.all(vals>=0);parts.append(emit(vals,w));at+=n
  assert at==len(stored);z=desc+np.packbits(np.concatenate(parts)).tobytes()
 assert sha(z)==meta['wireSHA'];out=prefix+z+suffix;assert sha(out)==meta['sourceSHA'];return out
groups=collections.defaultdict(list)
for q in json.load(open('studies/4403/out/result.json'))['rows']:groups[q['source'],q['fullValueSHA']].append(q)
rows=[]
for (source,digest),variants in sorted(groups.items()):
 if len(variants)<2:continue
 originals=[];recipes=[];raw=None
 for q in variants:
  b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];v=external(b);assert sha(v)==digest
  if raw is not None:assert raw==v
  else:raw=v
  m=messages(b)[0][0];f=m['fields'][0];q=dict(q);q['bitmapOffset']=f['bitmapRef'] if f['bitmapRef'] is not None else -1;q['bitmapLength']=next(a['length'] for a in m['sections'] if a['offset']==q['bitmapOffset']) if q['bitmapOffset']>=0 else 0
  off,n=q['wireOffset'],q['wireBytes'];pre=b[:off];suffix=b[off+n:];dn=q.get('descriptorBytes',0)+((q['order']+1)*q.get('extra',0) if q.get('order') else 0);desc=b[off:off+dn]
  meta=json.dumps(q,sort_keys=True,separators=(',',':')).encode();recipe=pack(pre)+pack(suffix)+pack(meta)+pack(desc);assert construct(pre,suffix,q,desc,raw)==b;recipes.append(recipe);originals.append(b)
 head=pack(source.encode())+pack(bytes.fromhex(digest))+pack(struct.pack('>Q',len(variants)))+b''.join(pack(q['file'].encode()) for q in variants)
 bundles={'ordinary':head+pack(b'O')+b''.join(pack(b) for b in originals),'raw':head+pack(b'R')+pack(raw)+b''.join(pack(r) for r in recipes)}
 for i,q in enumerate(variants):bundles[q['packingType']+str(q['order'])]=head+pack(b'C')+pack(struct.pack('>Q',i))+pack(originals[i])+b''.join(pack(r) for j,r in enumerate(recipes) if i!=j)
 costs={}
 for k,b in bundles.items():
  z=zlib.compress(b,9);r=Reader(zlib.decompress(z));assert r.take().decode()==source and r.take()==bytes.fromhex(digest) and r.take()==struct.pack('>Q',len(variants));assert [r.take().decode() for q in variants]==[q['file'] for q in variants]
  mode=r.take()
  if mode==b'O':reconstructed=[r.take() for q in variants]
  else:
   ci=-1 if mode==b'R' else struct.unpack('>Q',r.take())[0];c=r.take();v=c if ci<0 else external(c);assert sha(v)==digest
   reconstructed=[]
   for i,q in enumerate(variants):
    if i==ci:reconstructed.append(c);continue
    pr=Reader(r.take());prefix=pr.take();suffix=pr.take();meta=json.loads(pr.take());desc=pr.take();assert pr.i==len(pr.b);reconstructed.append(construct(prefix,suffix,meta,desc,v))
  assert r.i==len(r.b) and reconstructed==originals;costs[k]=dict(serialized=len(b),zlib=len(z),sha=sha(z))
 rows.append(dict(source=source,variants=len(variants),sourceValueSHA=digest,rawBytes=len(raw),physical=sum(map(len,originals)),costs=costs));print(source,{k:v['zlib'] for k,v in costs.items()},file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'variants':sum(r['variants'] for r in rows),'ordinary':sum(r['costs']['ordinary']['zlib'] for r in rows),'raw':sum(r['costs']['raw']['zlib'] for r in rows),'best':sum(min(v['zlib'] for v in r['costs'].values()) for r in rows)},separators=(',',':')))
