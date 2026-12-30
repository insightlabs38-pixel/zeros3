import pathlib,sys,json,numpy as np,scipy.io as sio,zstandard as zz,struct,hashlib,collections,random
root=pathlib.Path(sys.argv[1]);z=zz.ZstdCompressor(level=3,threads=0,write_checksum=True);dec=zz.ZstdDecompressor();results=[]
def uv(x):
 b=bytearray()
 while x>=128:b.append((x&127)|128);x>>=7
 b.append(x);return b
def rd(b,p):
 v=0;s=0
 while True:
  x=b[p];p+=1;v|=(x&127)<<s
  if x<128:return v,p
  s+=7;assert s<64
def encoded(tile,span,w,triples):
 by=collections.defaultdict(list);vals=bytearray();coords=bytearray()
 for r,c,v in sorted(triples):by[r].append((c,v))
 coords+=uv(len(by));prev=tile[0]*span-1
 for r,a in sorted(by.items()):
  coords+=uv(r-prev);prev=r;coords+=uv(len(a));last=tile[1]*span-1
  for c,v in a:coords+=uv(c-last);last=c;vals+=v.to_bytes(w,'little')
 sh=np.frombuffer(vals,dtype='u1').reshape(-1,w).T.copy().tobytes()
 raw=[bytes([i])+struct.pack('<I',len(coords))+coords+v for i,v in enumerate((bytes(vals),sh))];wire,mode=min([(z.compress(q),i)for i,q in enumerate(raw)],key=lambda p:len(p[0]));q=dec.decompress(wire);assert q==raw[mode];cn=struct.unpack_from('<I',q,1)[0];p=q[5:5+cn];v=q[5+cn:];v=np.frombuffer(v,dtype='u1').reshape(w,-1).T.copy().tobytes() if mode else v;at=0;nr,at=rd(p,at);r=tile[0]*span-1;rec=[];vi=0
 for _ in range(nr):
  d,at=rd(p,at);r+=d;k,at=rd(p,at);c=tile[1]*span-1
  for j in range(k):d,at=rd(p,at);c+=d;rec.append((r,c,int.from_bytes(v[vi:vi+w],'little')));vi+=w
 assert rec==sorted(triples) and at==len(p) and vi==len(v);rows={r for r,c,v in rec}|{c for r,c,v in rec};return dict(wire=len(wire),mask=2*((span+7)//8),rows=rows,entries=len(rec))
def stats(frames,n,extra,qs,hot):
 directory=192+sum(120+f['mask']+extra for f in frames);payload=sum(f['wire']for f in frames)
 uniform=sum(f['wire']*len(f['rows'])for f in frames)/n
 def sample(q):return sum(sum(f['wire']for f in frames if r in f['rows'])for r in q)/len(q)
 return dict(stored=directory+payload,directory=directory,frames=len(frames),uniformWarm=uniform,uniformCold=uniform+directory,heldoutWarm=sample(qs),hotWarm=sample(hot),batch32Cold=directory+sum(f['wire']for f in frames if not f['rows'].isdisjoint(qs)))
for a in json.load(open('studies/4946/out/source.json')):
 n=a['rows'];w=a['width'];m=sio.mmread(root/a['file']).tocoo();v=m.data.astype('<f'+str(w)).view('<u'+str(w));lower=[(int(r),int(c),int(b))for r,c,b in zip(m.row,m.col,v)if r>=c];assert len(lower)==a['stored'];parents=collections.defaultdict(list)
 for r,c,b in lower:parents[r//128,c//128].append((r,c,b))
 candidates={}
 for parent,triples in parents.items():
  options={}
  for span in (16,32,64,128):
   g=collections.defaultdict(list)
   for r,c,b in triples:g[r//span,c//span].append((r,c,b))
   frames=[encoded(k,span,w,v)for k,v in sorted(g.items())];assert sum(f['entries']for f in frames)==len(triples);options[span]=frames
  candidates[parent]=options
 rng=random.Random(41993);qs=[rng.randrange(n)for _ in range(32)];hot=[rng.randrange(0,n//8) if i%4!=0 else rng.randrange(n)for i in range(64)]
 fixed={str(span):stats([f for opts in candidates.values()for f in opts[span]],n,0,qs,hot)for span in (16,32,64,128)}
 mixed={}
 for lam in (0,.25,1,4,16,64):
  picked=[];counts=collections.Counter()
  for parent,opts in candidates.items():
   def price(fs):return sum(f['wire']+128+f['mask']+lam*f['wire']*len(f['rows'])/n for f in fs)
   span=min(opts,key=lambda x:(price(opts[x]),x));counts[span]+=1;picked.extend(opts[span])
  mixed[str(lam)]=stats(picked,n,8,qs,hot)|dict(spans=dict(counts))
 results.append(dict(name=a['name'],lower=len(lower),fixed=fixed,mixed=mixed))
print(json.dumps(results,separators=(',',':')))
