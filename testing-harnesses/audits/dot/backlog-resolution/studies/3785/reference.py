"""Redacted parent possession model: omitted data is UNKNOWN, never an implicit zero."""
import pathlib,sys,json,hashlib,zlib
base=pathlib.Path(sys.argv[1]);meta=json.load(open(sys.argv[2]));sha=lambda b:hashlib.sha256(b).hexdigest()
stages={}
for s in meta['stages']:
 f={}
 for x in s['files']:
  b=(base/s['stage']/x['name']).read_bytes();assert len(b)==x['size'] and sha(b)==x['sha'];f[x['name']]=b
 stages[s['stage']]=f
def chunks(b,k):return [b[i:i+k]for i in range(0,len(b),k)]
def framebytes(b):return len(zlib.compress(b,3))+48
def run(parent,targets,other,block):
 source={f:chunks(v,block)for f,v in parent.items()}
 branches=[{f:chunks(v,block)for f,v in target.items()}for target in targets]
 changed=[]
 for target in branches:
  edits={}
  for f,ps in target.items():
   old=source.get(f,[])
   for i,v in enumerate(ps):
    if i>=len(old) or v!=old[i]:edits[f,i]=v
  changed.append(edits)
 keep={};unknown=set()
 for f,ps in source.items():
  for i,v in enumerate(ps):
   pos=f,i
   if all(i>=len(target.get(f,[])) or pos in edits for target,edits in zip(branches,changed)):unknown.add(pos)
   else:keep[pos]=v
 assert len(keep)+len(unknown)==sum(map(len,source.values()))
 assert keep.keys().isdisjoint(unknown)
 def restore(target,edits):
  out={}
  for f,ps in target.items():
   got=[]
   for i in range(len(ps)):
    pos=f,i
    if pos in edits:got.append(edits[pos])
    elif pos in keep:got.append(keep[pos])
    else:raise ValueError('requested bytes absent')
   out[f]=b''.join(got)
  return out
 for t,ed in zip(branches,changed):
  assert restore(t,ed)=={f:b''.join(v)for f,v in t.items()}
 # This is not a full parent replica. For any unknown page, a read must
 # report missing possession. It may not manufacture zero/hole semantics.
 if unknown:
  try:restore(source,{});raise AssertionError('partial parent treated as full')
  except ValueError:pass
  # At least one actual affected nonzero page shows the difference from zero.
  zero_count=sum(not any(source[f][i])for f,i in unknown)
 else:zero_count=0
 o={f:chunks(v,block)for f,v in other.items()}
 oe={(f,i):v for f,ps in o.items()for i,v in enumerate(ps)if i>=len(source.get(f,[]))or v!=source[f][i]}
 other_ok=True
 try:assert restore(o,oe)=={f:b''.join(v)for f,v in o.items()}
 except ValueError:other_ok=False
 # Marginal lossless compressed payload estimate, charge one record envelope
 # per retained/changed block and explicit unknown 16-byte coordinate entry.
 oldbytes=sum(framebytes(v)for ps in source.values()for v in ps)
 newbytes=sum(framebytes(v)for v in keep.values())+16*len(unknown)
 delta=sum(framebytes(v)for e in changed for v in e.values())
 return dict(block=block,parent_blocks=sum(map(len,source.values())),unknown=len(unknown),unknown_zero=zero_count,withheld=sum(len(source[f][i])for f,i in unknown),full_parent_wire=oldbytes,partial_parent_wire=newbytes,branch_delta_wire=delta,known_target_sha=[{f:sha(v)for f,v in t.items()}for t in targets],other_exact=other_ok)
rows=[]
for block in (4096,16384,65536):
 for names in (('left','right'),('left-checkpoint','right-checkpoint'),('left','right-checkpoint')):
  rows.append(dict(source='sqlite',targets=names,**run(stages['base'],[stages[n]for n in names],stages['base'],block)))
# Actual dense model checkpoint sibling selections from same explicit full
# parent; these are independent target cuts, not a claim of training forks.
p=pathlib.Path(sys.argv[3]);pins=json.load(open(sys.argv[4]))
for seed in (17,43,91):
 def data(cut):
  v=(p/f'{seed}-{cut}'/'state.safetensors').read_bytes();x=next(x for x in pins if x['seed']==seed and x['cut']==cut);assert sha(v)==x['sha256'];return {'state.safetensors':v}
 for block in (4096,16384,65536):rows.append(dict(source=f'model-{seed}',targets=(5,9,13),**run(data(4),[data(5),data(9),data(13)],data(4),block)))
print(json.dumps(rows,sort_keys=True,separators=(',',':')))
