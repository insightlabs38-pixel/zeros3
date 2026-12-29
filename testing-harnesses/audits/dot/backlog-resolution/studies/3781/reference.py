"""Real exact 113-byte frame envelope and dependency reachability, private experiment."""
import hashlib,struct,zlib,json,pathlib,sys,collections
root=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
H=struct.Struct('<BIIII32s32s32s');assert H.size==113
sha=lambda b:hashlib.sha256(b).digest()
def plane(b):return b''.join(b[i::8]for i in range(8))
def unplane(b):
 assert len(b)%8==0;n=len(b)//8;o=bytearray(len(b))
 for i in range(8):o[i::8]=b[i*n:(i+1)*n]
 return bytes(o)
def xor(a,b):assert len(a)==len(b);return bytes(i^j for i,j in zip(a,b))
def encode(cut,shard,raw,prev):
 variants=[(0,zlib.compress(raw,3))]
 if shard!=0:
  variants.append((1,zlib.compress(plane(raw),3)))
  if prev is not None and (cut-4)%4!=0:
   delta=xor(raw,prev);variants.extend([(2,zlib.compress(delta,3)),(3,zlib.compress(plane(delta),3))])
 typ,wire=min(variants,key=lambda x:(len(x[1]),x[0]))
 return H.pack(typ,cut,shard,len(raw),len(wire),sha(raw),sha(wire),sha(prev)if typ in (2,3) else bytes(32))+wire
def decode(frame,expected_cut,expected_shard,prev):
 typ,cut,shard,n,k,want,wirehash,parent=H.unpack(frame[:H.size]);wire=frame[H.size:]
 if typ not in range(4) or cut!=expected_cut or shard!=expected_shard or k!=len(wire) or sha(wire)!=wirehash:raise ValueError('frame identity')
 if typ in (2,3):
  if prev is None or len(prev)!=n or sha(prev)!=parent:raise ValueError('missing or wrong predecessor')
 elif parent!=bytes(32):raise ValueError('unexpected parent')
 dec=zlib.decompressobj();raw=dec.decompress(wire,n+1)
 if not dec.eof or dec.unused_data or dec.unconsumed_tail or len(raw)!=n:raise ValueError('compressed extent')
 if typ in (1,3):raw=unplane(raw)
 if typ in (2,3):raw=xor(raw,prev)
 if sha(raw)!=want:raise ValueError('expanded identity')
 return raw
rows=[]
for seed in (17,43,91):
 src={};frames={};filepins={x['cut']:x for x in pins if x['seed']==seed}
 for cut,p in filepins.items():
  raw=(root/f'{seed}-{cut}'/'state.safetensors').read_bytes();assert sha(raw).hex()==p['sha256']
  end=struct.unpack_from('<Q',raw)[0]+8;head,body=raw[:end],raw[end:];n=len(body)//8;cuts=[(n*i//4)*8 for i in range(5)]
  src[cut]=[head]+[body[cuts[i]:cuts[i+1]]for i in range(4)]
  for s,v in enumerate(src[cut]):
   prev=src.get(cut-1,[None]*5)[s];f=encode(cut,s,v,prev);assert decode(f,cut,s,prev)==v
   if H.unpack(f[:H.size])[0] in (2,3):
    bad=bytearray(prev);bad[0]^=1
    try:decode(f,cut,s,bytes(bad));raise AssertionError('wrong predecessor accepted')
    except ValueError:pass
   frames[cut,s]=f
 def closure(target,omit=None):
  needed=set();cache={}
  def visit(c,s):
   k=(c,s)
   if k in cache:return cache[k]
   if k==omit:raise ValueError('absent frame')
   f=frames[k];need=H.unpack(f[:H.size])[0] in (2,3)
   prev=visit(c-1,s) if need else None
   needed.add(k);cache[k]=decode(f,c,s,prev);return cache[k]
  restored=b''.join(visit(target,s)for s in range(5));assert sha(restored).hex()==filepins[target]['sha256']
  return needed
 receipts=[]
 for target in range(4,17):
  need=closure(target);delta_members=[k for k in need if k[0]<target]
  if delta_members:
   try:closure(target,min(delta_members));raise AssertionError('missing required predecessor accepted')
   except ValueError:pass
  receipts.append(dict(target=target,frames=len(need),wire=sum(len(frames[k])for k in need),sha=filepins[target]['sha256']))
 # Publish only a representative selected cut13 closure and unrelated control.
 d=out/str(seed);d.mkdir(exist_ok=True);need=closure(13)
 manifest=[]
 for cut,s in sorted(need):
  f=frames[cut,s];p=d/f'{cut:02}-{s}.frame';p.write_bytes(f);manifest.append(dict(cut=cut,shard=s,path=p.name,sha=sha(f).hex(),size=len(f)))
 manifest_body=json.dumps(dict(seed=seed,target=13,expected_sha=filepins[13]['sha256'],frames=manifest),sort_keys=True,separators=(',',':')).encode()
 (d/'manifest.json').write_bytes(manifest_body)
 rows.append(dict(seed=seed,records=receipts,selected=manifest,selected_cut=13,manifest_sha=sha(manifest_body).hex(),manifest_size=len(manifest_body),unrelated_frame=len(frames[16,0])))
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
