"""Actual inline ZRN1 source model: rolling retention-aware virtual leaf economics.
Independent external Zstd3 charge, no native representation or physical claim.
"""
import pathlib,sys,json,hashlib,random,zstandard as zs,collections
p=pathlib.Path(__file__).parent.parent/'4964'/'reference.py'
source=p.read_text();exec(source[:source.index("root=pathlib.Path(sys.argv[1]);out=[]")])
root=pathlib.Path(sys.argv[1]);out=[];z=zs.ZstdCompressor(level=3);d=zs.ZstdDecompressor()
RECORD=64;MAP=40
def codec(b):
 q=z.compress(b);assert d.decompress(q)==b
 return min(len(b),len(q))
def corpus(family,n):
 vals=[];h=hashlib.sha256()
 for f in sorted((root/family).rglob('*.go')):
  for v in f.read_bytes().splitlines():
   if not v or len(v)>1024:continue
   vals.append(v);h.update(u(len(v)));h.update(v)
   if len(vals)==n:break
  if len(vals)==n:break
 assert len(vals)==n
 return [(f'record/{i*2:09d}'.encode(),v) for i,v in enumerate(vals)],h.hexdigest()
for family,n in [('src/cmd/compile/internal/ssa',50000),('src/cmd/compile/internal/types2',25000)]:
 original,sourceSHA=corpus(family,n)
 for pattern,k in [('scatter',100),('dense',1000)]:
  rows=list(original);rng=random.Random(4965+k);allnodes={};versions=[];history=[]
  full={};vector={};states={x:{} for x in ('physical','depth1-static','depth1-adaptive')}
  cumul={x:0 for x in states}
  peak={x:0 for x in states}
  for gen in range(7):
   if gen:
    which=sorted(rng.sample(range(n),k)) if pattern=='scatter' else list(range((gen*791)%(n-k),(gen*791)%(n-k)+k))
    for j,i in enumerate(which):
     key,v=rows[i]
     if (gen+j)%4==0:v=v[:max(1,len(v)//2)] if len(v)>1 else v+b'x'
     else:v=bytes([v[0]^1])+v[1:]
     rows[i]=(key,v)
   rootHash,nodes,layers=build(rows);versions.append(set(nodes))
   allnodes.update(nodes)
   for h,b in nodes.items():
    if h not in full:full[h]=codec(b)+RECORD
   for h in layers[0]:
    if h not in vector:vector[h]=keyvector(nodes[h])
   retained=set().union(*versions[-2:]);log=dict(gen=gen,canonicalRoot=rootHash.hex(),liveLogicalNodes=len(retained),policies={})
   for name,old in states.items():
    # Each representation is (charge, optional materialized base hash).
    # Prior state contains only available exact live target/base objects.
    state=dict(old);new=set(nodes)-set(old);candidates=collections.defaultdict(list)
    for h,(charge,dep) in old.items():
     if dep is None and h in vector:candidates[vector[h]].append(h)
    for h in sorted(new):
     best=(full[h],None)
     if name!='physical' and h in vector:
      # deterministic bounded set of compatible currently materialized bases
      feasible=sorted(candidates.get(vector[h],[]))[-4:]
      for base in feasible:
       assert base in old and old[base][1] is None
       q=recipe(allnodes[base],allnodes[h])
       if q is None:continue
       cost=codec(q)+RECORD+MAP
       if cost<best[0]:best=(cost,base)
     state[h]=best
    proposed=dict(state);new_materialized=0;old_materialized=0;net_gain=0
    if name=='depth1-adaptive':
     targets=collections.defaultdict(list)
     for h in retained:
      dep=state[h][1]
      if dep is not None and dep not in retained:targets[dep].append(h)
     for base,hs in targets.items():
      assert state[base][1] is None
      keep=state[base][0]+sum(state[h][0] for h in hs)
      materialize=sum(full[h] for h in hs)
      if materialize<keep:
       net_gain+=keep-materialize
       for h in hs:
        state[h]=(full[h],None)
        if h in new:new_materialized+=1
        else:old_materialized+=1
    # Proposed recipes converted before write are charged physical once.
    writes=sum(state[h][0] for h in new)
    writes+=sum(full[h] for h in retained-set(new) if proposed[h][1] is not None and state[h][1] is None)
    live=set(retained)
    for h in retained:
     dep=state[h][1]
     if dep is not None:assert state[dep][1] is None;live.add(dep)
    # Actual post-prune state: cannot choose removed bases later.
    state={h:state[h] for h in live}
    pinned=live-retained;total=sum(v[0] for v in state.values());cumul[name]+=writes;peak[name]=max(peak[name],total)
    states[name]=state
    log['policies'][name]=dict(liveCharge=total,newWriteCharge=writes,cumulativeWriteCharge=cumul[name],peakLiveCharge=peak[name],
      extraBaseNodes=len(pinned),extraBaseCharge=sum(state[h][0] for h in pinned),
      liveRecipes=sum(1 for h in retained if state[h][1] is not None),
      prospectiveConversions=new_materialized,existingConversions=old_materialized,netImmediateRelease=net_gain)
   # Independent optimizer arithmetic: never exceed static physical cost on the
   # same exact current candidate set after deciding orphaned base groups;
   # different historical candidate states may still yield varied economics.
   history.append(log)
  out.append(dict(family=family,pattern=pattern,edits=k,sourceSHA=sourceSHA,retainedGenerations=2,recordCharge=RECORD,recipeMapping=MAP,history=history))
print(json.dumps(out,indent=2))
