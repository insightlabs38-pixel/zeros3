"""Independent external compression/history economics on the exact 4964 model.
Depth-one source-backed recipes only; no native physical allocation claim.
"""
import pathlib,sys,json,hashlib,random,zstandard as zs
p=pathlib.Path(__file__).parent.parent/'4964'/'reference.py'
source=p.read_text();exec(source[:source.index("root=pathlib.Path(sys.argv[1]);out=[]")])
root=pathlib.Path(sys.argv[1]);out=[]
LEVELS=(1,3,9)
# Equal record estimate for both physical and recipe records, plus an
# additional conservative recipe-target mapping estimate. These are not
# measured native index bytes; report exact codec lengths separately.
RECORD=64; MAP=40
cs={l:zs.ZstdCompressor(level=l) for l in LEVELS};ds=zs.ZstdDecompressor()
def comp(b,l):
 z=cs[l].compress(b);assert ds.decompress(z)==b
 return min(len(b),len(z))
def corpus(family,n):
 vals=[];h=hashlib.sha256()
 for f in sorted((root/family).rglob('*.go')):
  for line in f.read_bytes().splitlines():
   if not line or len(line)>1024:continue
   vals.append(line);h.update(u(len(line)));h.update(line)
   if len(vals)==n:break
  if len(vals)==n:break
 assert len(vals)==n
 return [(f'record/{i*2:09d}'.encode(),v) for i,v in enumerate(vals)],h.hexdigest()
for family,n in [('src/cmd/compile/internal/ssa',50000),('src/cmd/compile/internal/types2',25000)]:
 original,sourceSHA=corpus(family,n)
 for pattern,k in [('scatter',100),('dense',1000)]:
  rows=list(original);rng=random.Random(4965+k);allnodes={};versions=[];log=[];rawtotal=0
  physical={l:{} for l in LEVELS}
  rep={l:{} for l in LEVELS}
  matkeys={l:{} for l in LEVELS}
  # repr value: (exact charged byte estimate, source dependency or None,
  # codec payload bytes excluding modeled record/mapping charge)
  for gen in range(7):
   if gen:
    which=sorted(rng.sample(range(n),k)) if pattern=='scatter' else list(range((gen*791)% (n-k), (gen*791)%(n-k)+k))
    for j,i in enumerate(which):
     key,v=rows[i]
     if (gen+j)%4==0:
      v=v[:max(1,len(v)//2)] if len(v)>1 else v+b'x'
     else:v=bytes([v[0]^1])+v[1:]
     rows[i]=(key,v)
   rootHash,nodes,layers=build(rows);versions.append(set(nodes));fresh=set(nodes)-set(allnodes)
   # deterministic candidate ordering, leaf sequence in actual canonical build
   leaves=[h for h in layers[0] if h in fresh];upper=sorted(fresh-set(leaves))
   allnodes.update(nodes)
   row=dict(gen=gen,root=rootHash.hex(),freshNodes=len(fresh),rawNew=sum(len(nodes[h]) for h in fresh),levels={})
   for l in LEVELS:
    p=physical[l];a=rep[l];m=matkeys[l];np=nr=0;nrp=0;pc=rc=0
    for h in upper+leaves:
     b=nodes[h];rawcodec=comp(b,l);cost=rawcodec+RECORD;p[h]=(cost,None,rawcodec)
     best=(cost,None,rawcodec)
     if h in leaves:
      kv=keyvector(b)
      # Search recent compatible materialized leaves only (bounded depth 1).
      for old in m.get(kv,[])[-4:]:
       q=recipe(allnodes[old],b)
       if q is None:continue
       qcodec=comp(q,l);charge=qcodec+RECORD+MAP
       if charge<best[0]:best=(charge,old,qcodec)
      if best[1] is None:m.setdefault(kv,[]).append(h)
     a[h]=best;np+=p[h][0];nr+=best[0];pc+=rawcodec;rc+=best[2]
     if best[1] is not None:
      nrp+=1;assert a[best[1]][1] is None
    # Exact logical closure in last two versions plus base dependencies for recipe leaves.
    retained=set().union(*versions[-2:]);alt=set(retained)
    for h in tuple(retained):
     dep=a[h][1]
     if dep is not None:alt.add(dep);assert a[dep][1] is None
    pb=sum(p[h][0] for h in retained);ab=sum(a[h][0] for h in alt)
    row['levels'][str(l)]=dict(newPhysicalCharge=np,newRecipeCharge=nr,newPhysicalCodec=pc,newRecipeCodec=rc,recipeNodes=nrp,
        retainedAllPhysical=sum(v[0] for v in p.values()),retainedAllRecipe=sum(v[0] for v in a.values()),
        lastTwoPhysical=pb,lastTwoRecipe=ab,extraPinnedBaseNodes=len(alt-retained),extraPinnedBaseCharge=sum(a[h][0] for h in alt-retained))
   log.append(row)
  out.append(dict(family=family,pattern=pattern,edits=k,sourceSHA=sourceSHA,modelRecordCharge=RECORD,modelRecipeMappingCharge=MAP,generations=log))
print(json.dumps(out,indent=2))
