"""Tiered exact byte checkpoint reference. Real CPU inputs; modeled arrivals/failures."""
import pathlib,sys,json,hashlib,zlib,struct,statistics
base=pathlib.Path(sys.argv[1]);pins=json.load(open(sys.argv[2]));sha=lambda b:hashlib.sha256(b).hexdigest()
old=json.load(open(pathlib.Path(__file__).parent.parent/'3490/out/producer.json'))
assert [x for x in pins if x['cut'] in (4,5)]==old
def xor(a,b):assert len(a)==len(b);return bytes(x^y for x,y in zip(a,b))
def planes(b):assert len(b)%8==0;return b''.join(b[i::8]for i in range(8))
def unplanes(b):
 n=len(b)//8;o=bytearray(len(b))
 for i in range(8):o[i::8]=b[i*n:(i+1)*n]
 return bytes(o)
def encoded(cur,prev,base,body):
 # Header is always full (variable length), payload candidates are byte-exact.
 variants=[('full',zlib.compress(cur,3))]
 if body:variants.append(('full-planes',zlib.compress(planes(cur),3)))
 if not base and prev is not None:
  d=xor(cur,prev);variants.extend([('xor',zlib.compress(d,3)),('xor-planes',zlib.compress(planes(d),3))])
 typ,wire=min(variants,key=lambda k:(len(k[1]),k[0]))
 # Conservative serialized envelope: tag, explicit cut/frame IDs, extent,
 # raw and wire SHA and dependency digest; header/full frame still charged.
 return typ,wire,len(wire)+113
def recover(frame,prev):
 typ,body,_=frame;v=zlib.decompress(body)
 if typ=='full':return v
 if typ=='full-planes':return unplanes(v)
 if typ=='xor-planes':v=unplanes(v)
 return xor(v,prev)
results=[]
for seed in (17,43,91):
 rows=[x for x in pins if x['seed']==seed];steps=[x['cut']for x in rows];assert steps==list(range(4,17))
 raw={};whole={}
 for x in rows:
  f=(base/f"{seed}-{x['cut']}"/'state.safetensors').read_bytes();assert sha(f)==x['sha256']
  n=struct.unpack_from('<Q',f)[0]+8;head,body=f[:n],f[n:];m=json.loads(head[8:])
  for k,v in m.items():
   if k!='__metadata__':a,z=v['data_offsets'];assert sha(body[a:z])==x['tensors'][k]
  words=len(body)//8;cuts=[(words*i//4)*8 for i in range(5)]
  raw[x['cut']]=[head]+[body[cuts[i]:cuts[i+1]]for i in range(4)]
  whole[x['cut']]=x['sha256']
 for policy in ('full-remote','tiered-base','tiered-all'):
  bases={t for t in steps if policy=='full-remote' or (t-steps[0])%4==0}
  frames={};arrivals={}
  for t in steps:
   for s,cur in enumerate(raw[t]):
    f=encoded(cur,None if s==0 or t==steps[0] else raw[t-1][s],t in bases or s==0,s!=0)
    frames[t,s]=f
    assert recover(f,raw[t-1][s] if t>steps[0] else None)==cur
    # All local payloads were produced before the modeled commit tick.
    # Peer/remote randomized deterministic per-shard arrival lags, not measured.
    peer=t+((t*7+s*3+seed)%3)
    remote=t+1+((t*11+s*5+seed)%5) if policy in ('full-remote','tiered-all') or t in bases else None
    if t==steps[0]:peer=remote=t # explicit completed bootstrap
    arrivals[t,s]=(t,peer,remote)
  observations=[]
  for now in range(steps[0],steps[-1]+1):
   watermark=max(t for t in bases if t<=now and all(arrivals[t,s][2] is not None and arrivals[t,s][2]<=now for s in range(5)))
   # Retain the latest universally committed full base plus all newer records.
   # Old objects in a given tier are never credited after reclamation.
   eligible=[(t,s)for t,s in frames if watermark<=t<=now]
   for mode in ('local','peer','remote','one-local-shard-lost'):
    recovered={};readbytes={};per_shard={}
    for s in range(5):
     avail=set()
     for t in range(watermark,now+1):
      a=arrivals[t,s]
      tiers=([0,1,2] if mode=='local' or mode=='one-local-shard-lost' and s!=2 else [1,2] if mode in ('peer','one-local-shard-lost') else [2])
      remote_committed=all(arrivals[t,j][2] is not None and arrivals[t,j][2]<=now for j in range(5))
      # A staged remote shard is not readable even through a mixed local/peer
      # recovery path until the global remote commit marker exists.
      if not any(a[i] is not None and a[i]<=now and (i!=2 or remote_committed) for i in tiers):continue
      frame=frames[t,s]
      if not frame[0].startswith('full') and t-1 not in avail:continue
      data=recover(frame,recovered.get((t-1,s)));assert data==raw[t][s]
      avail.add(t);recovered[t,s]=data
      readbytes[t,s]=frame[2]+(readbytes[t-1,s] if not frame[0].startswith('full') else 0)
     per_shard[s]=avail
    common=set.intersection(*per_shard.values());assert common
    latest=max(common);bad_min=min(max(v)for v in per_shard.values())
    assert sha(b''.join(recovered[latest,s]for s in range(5)))==whole[latest]
    observations.append(dict(now=now,watermark=watermark,mode=mode,latest=latest,min_latest=bad_min,unsafe_min=bad_min not in common,rollback=now-latest,
        restored_wire=sum(readbytes[latest,s]for s in range(5)),
        resident=[sum(frames[t,s][2]for t,s in eligible if arrivals[t,s][i] is not None and arrivals[t,s][i]<=now)for i in range(3)]))
  transfer=[sum(f[2]for (t,s),f in frames.items()if arrivals[t,s][i] is not None)for i in range(3)]
  # Explicit non-prefix availability control from real independently full
  # cut4/5/6 shards; this is outside the watermark ordering assumption.
  hole_control=None
  if policy=='full-remote':
   available=[{4,6},{4,5},{4,5,6},{4,5,6},{4,5,6}]
   common=set.intersection(*available);naive=min(max(v) for v in available);exact=max(common)
   assert naive==5 and naive not in common and exact==4
   assert sha(b''.join(recover(frames[exact,s],None)for s in range(5)))==whole[exact]
   hole_control=dict(min_of_local_max=naive,complete_cut=exact)
  results.append(dict(hole_control=hole_control,seed=seed,policy=policy,raw_total=sum(sum(map(len,v))for v in raw.values()),transfer=transfer,frames={k:sum(f[0]==k for f in frames.values())for k in ('full','full-planes','xor','xor-planes')},observations=observations))
print(json.dumps(results,sort_keys=True,separators=(',',':')))
