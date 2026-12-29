"""Incremental possession hydration for actual selected descendant extension."""
import pathlib,sys,json,hashlib,zlib,itertools
root=pathlib.Path(sys.argv[1]);pin=json.load(open(sys.argv[2]));sha=lambda b:hashlib.sha256(b).hexdigest();stages={}
for x in pin['stages']:
 stages[x['stage']]={}
 for f in x['files']:
  b=(root/x['stage']/f['name']).read_bytes();assert len(b)==f['size'] and sha(b)==f['sha'];stages[x['stage']][f['name']]=b
rows=[]
for k in (4096,16384,65536):
 def chunk(v):return [v[i:i+k]for i in range(0,len(v),k)]
 source={f:chunk(v)for f,v in stages['base'].items()}
 ts={n:{f:chunk(b)for f,b in target.items()}for n,target in stages.items()}
 edits={n:{(f,i):v for f,ps in t.items()for i,v in enumerate(ps)if i>=len(source.get(f,[]))or v!=source[f][i]}for n,t in ts.items()}
 initial=('left-checkpoint','right-checkpoint')
 unknown={(f,i)for f,ps in source.items()for i,v in enumerate(ps)if all(i>=len(ts[n].get(f,[]))or(f,i)in edits[n]for n in initial)}
 known={(f,i):v for f,ps in source.items()for i,v in enumerate(ps)if(f,i)not in unknown}
 def needed(n):
  return {(f,i)for f,ps in ts[n].items()for i in range(len(ps))if(f,i)not in edits[n]}
 def restore(n,have):
  out={}
  for f,ps in ts[n].items():
   got=[]
   for i in range(len(ps)):
    coord=f,i
    if coord in edits[n]:got.append(edits[n][coord])
    elif coord in have:got.append(have[coord])
    else:raise ValueError('source block not possessed')
   out[f]=b''.join(got)
  assert out==stages[n]
 def wire(v):return len(zlib.compress(v,3))+48
 for n in initial:restore(n,known)
 for order in (('left','right'),('right','left'),('left',),('right',),('base',)):
  have=known.copy();history=[]
  for n in order:
   missing=needed(n)-have.keys();assert missing<=unknown
   if missing:
    try:restore(n,have);raise AssertionError('missing possession accepted')
    except ValueError:pass
   hydrated=0
   for f,i in sorted(missing):
    v=source[f][i];have[f,i]=v;hydrated+=wire(v)
   restore(n,have)
   history.append(dict(target=n,need=len(missing),hydrated_raw=sum(len(source[f][i])for f,i in missing),hydrated_wire=hydrated,remaining=len(unknown-have.keys()),target_delta_wire=sum(wire(v)for v in edits[n].values())))
  rows.append(dict(block=k,initial_unknown=len(unknown),initial_withheld_wire=sum(wire(source[f][i])for f,i in unknown),order=order,steps=history))
 # Order-independent final retained source coverage for same requested set.
 a,b=rows[-5],rows[-4];assert sum(x['hydrated_wire']for x in a['steps'])==sum(x['hydrated_wire']for x in b['steps'])
print(json.dumps(rows,separators=(',',':'),sort_keys=True))
