"""Actual optimizer frames: previous delta vs bounded direct anchor vs adaptive."""
import hashlib,struct,zlib,json,pathlib,sys,statistics
root=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]))
H=struct.Struct('<BIIIII32s32s32s');assert H.size==117
sha=lambda b:hashlib.sha256(b).digest()
def plane(b):return b''.join(b[i::8]for i in range(8))
def unplane(b):
 n=len(b)//8;o=bytearray(len(b))
 for i in range(8):o[i::8]=b[i*n:(i+1)*n]
 return bytes(o)
def xor(a,b):assert len(a)==len(b);return bytes(i^j for i,j in zip(a,b))
def choose(raw,prev,shard):
 if prev is None:
  arms=[(0,zlib.compress(raw,3))]
  if shard:arms.append((1,zlib.compress(plane(raw),3)))
 else:
  d=xor(raw,prev);arms=[(2,zlib.compress(d,3)),(3,zlib.compress(plane(d),3))]
 return min(arms,key=lambda v:(len(v[1]),v[0]))
def encode(c,s,raw,parent,prior):
 typ,wire=choose(raw,prior,s)
 return H.pack(typ,c,s,len(raw),len(wire),parent if prior is not None else 0,sha(raw),sha(wire),sha(prior)if prior is not None else bytes(32))+wire
def decode(f,c,s,resolve):
 typ,cut,shard,n,k,parent,want,wirehash,ph=H.unpack(f[:H.size]);wire=f[H.size:]
 assert (cut,shard)==(c,s) and k==len(wire) and sha(wire)==wirehash
 z=zlib.decompressobj();v=z.decompress(wire,n+1);assert z.eof and not z.unused_data and not z.unconsumed_tail and len(v)==n
 if typ in (1,3):v=unplane(v)
 if typ in (2,3):
  assert 4<=parent<c;p=resolve(parent,s);assert sha(p)==ph and len(p)==n;v=xor(v,p)
 else:assert parent==0 and ph==bytes(32)
 assert sha(v)==want
 return v
out=[]
for seed in (17,43,91):
 src={};hashes={}
 for p in pins:
  if p['seed']!=seed:continue
  r=(root/f"{seed}-{p['cut']}"/'state.safetensors').read_bytes();assert sha(r).hex()==p['sha256']
  n=struct.unpack_from('<Q',r)[0]+8;header,body=r[:n],r[n:];words=len(body)//8;cut=[words*i//4*8 for i in range(5)]
  src[p['cut']]=[header]+[body[cut[i]:cut[i+1]]for i in range(4)];hashes[p['cut']]=p['sha256']
 for policy in ('full','chain','direct','bounded-2x'):
  frames={};cost={};rows=[]
  for c,state in src.items():
   base=c-(c-4)%4
   for s,raw in enumerate(state):
    full=encode(c,s,raw,0,None);options=[(len(full),len(full),0,full)]
    if s and c!=base and policy!='full':
     parents=([c-1] if policy=='chain' else [base] if policy=='direct' else sorted({base,c-1}))
     for parent in parents:
      f=encode(c,s,raw,parent,src[parent][s]);total=len(f)+cost[parent,s]
      if policy=='bounded-2x' and total>2*len(full):continue
      options.append((len(f),total,parent,f))
    _,total,parent,f=min(options,key=lambda v:(v[0],v[1],v[2]));frames[c,s]=f;cost[c,s]=total
   needed=set();cache={}
   def resolve(c,s):
    if (c,s) not in cache:
     needed.add((c,s));cache[c,s]=decode(frames[c,s],c,s,resolve)
    return cache[c,s]
   got=b''.join(resolve(c,s)for s in range(5));assert sha(got).hex()==hashes[c]
   cold=sum(len(frames[k])for k in needed);assert cold==sum(cost[c,s]for s in range(5))
   rows.append(dict(cut=c,wire=sum(len(frames[c,s])for s in range(5)),cold=cold,closure=len(needed),parents=[H.unpack(frames[c,s][:H.size])[5]for s in range(5)]))
  out.append(dict(seed=seed,policy=policy,stored=sum(len(f)for f in frames.values()),rows=rows))
print(json.dumps(out,separators=(',',':'),sort_keys=True))
