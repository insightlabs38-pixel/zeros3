import pathlib
p=pathlib.Path(__file__).resolve().parents[1]/'5490/slabs.py';ns={'__file__':str(p)}
exec(compile(p.read_text().split('# New disjoint query epochs',1)[0],str(p),'exec'),ns)
import hashlib,struct,gzip,tarfile,collections,json,bisect,math
base=ns['base'];out=base/'5491/out';source=ns['source'];meta=ns['meta']
train=(0,30,61,91,116,120);held=(3,15,42,70,102,117)
wanted={source['revision_manifest'][i]['name']:i for i in train+held};assert len(wanted)==12
queries={}
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz','r:gz') as z:
 for f in z:
  if f.name not in wanted:continue
  g=wanted[f.name];raw=z.extractfile(f).read();assert hashlib.sha256(raw).hexdigest()==source['revision_manifest'][g]['raw_sha256']
  adj=[collections.defaultdict(list),collections.defaultdict(list)]
  for l in raw.splitlines():
   if not l.strip() or l.startswith(b'#'):continue
   a,b,k=map(int,l.split());adj[0][a].append((b,k));adj[1][b].append((a,k))
  for d in range(2):
   vs=sorted(adj[d]);sampling=vs[17::max(1,len(vs)//40)];hubs=sorted(vs,key=lambda v:(-len(adj[d][v]),v))[:8]
   for v in set(sampling+hubs):queries[d,g,v]=sorted(adj[d][v])
rows=[]
for d in range(2):
 blob=(base/f'5486/out/dir{d}.carrier').read_bytes();assert hashlib.sha256(blob).hexdigest()==source['directions'][str(d)]['sha256']
 ds,header=ns['table'](blob);starts=[r[0]for r in ds]
 qblock=collections.defaultdict(list)
 for (dd,g,v),truth in queries.items():
  if dd==d:qblock[bisect.bisect_right(starts,v)-1].append((g,v,truth))
 options=[]
 for k,r in enumerate(ds):
  original=ns['oldblock'](blob,r);opts=[]
  for span in (122,64,32,16):
   bytes_=0;trainread=0;heldread=0
   for first in range(0,122,span):
    last=min(first+span,122);cut={}
    for v,ls in original.items():
     dest=[]
     for w,l,sp in ls:
      clipped=[(max(a,first),min(b,last))for a,b in sp if max(a,first)<min(b,last)]
      if clipped:dest.append((w,l,clipped))
     if dest:cut[v]=dest
    raw=ns['pack'](cut);b=gzip.compress(raw,compresslevel=6,mtime=0)
    assert ns['unpack'](gzip.decompress(b))==cut
    bytes_+=len(b)+64
    for g,v,truth in qblock[k]:
     if first<=g<last:
      got=[(w,l)for w,l,sp in cut.get(v,[])if any(a<=g<b for a,b in sp)]
      assert got==truth
      if g in train:trainread+=len(b)
      else:heldread+=len(b)
   if span==122:assert bytes_==r[4]+64
   opts.append(dict(span=span,bytes=bytes_,train=trainread,held=heldread))
  options.append(opts)
 basebytes=sum(q[0]['bytes']for q in options)+48+len(meta)+32
 basetrain=sum(q[0]['train']for q in options);baseheld=sum(q[0]['held']for q in options)
 for share in (0,.1,.25,.5):
  # Round incremental charges upward, negative extras conservatively ignored.
  unit=256;cap=int(basebytes*share)//unit
  prev=[0]*(cap+1);take=[]
  for opts in options:
   vals=[max(0,o['bytes']-opts[0]['bytes']) for o in opts];cost=[(v+unit-1)//unit for v in vals];benefit=[opts[0]['train']-o['train'] for o in opts]
   next_=prev.copy();sel=bytearray(cap+1)
   for j in range(1,len(opts)):
    for c in range(cost[j],cap+1):
     score=prev[c-cost[j]]+benefit[j]
     if score>next_[c]:next_[c]=score;sel[c]=j
   take.append((sel,cost));prev=next_
  c=cap;selected=[]
  for sel,cost in reversed(take):
   j=sel[c];selected.append(j);c-=cost[j]
  selected.reverse();chosen=[a[j]for a,j in zip(options,selected)]
  size=sum(o['bytes']for o in chosen)+48+len(meta)+32;assert size<=basebytes*(1+share)
  r={'direction':d,'budget_share':share,'base_bytes':basebytes,'total_bytes':size,'baseline_train':basetrain,'train':sum(o['train']for o in chosen),'baseline_held':baseheld,'held':sum(o['held']for o in chosen),'selected':dict(collections.Counter(o['span']for o in chosen)),'widths':[o['span']for o in chosen]}
  rows.append(r);print({k:v for k,v in r.items()if k!='widths'},flush=True)
 for j in range(1,4):
  r={'direction':d,'global_width':options[0][j]['span'],'base_bytes':basebytes,'total_bytes':sum(o[j]['bytes']for o in options)+48+len(meta)+32,'baseline_train':basetrain,'train':sum(o[j]['train']for o in options),'baseline_held':baseheld,'held':sum(o[j]['held']for o in options)};rows.append(r);print(r,flush=True)
(out/'adaptive.json').write_text(json.dumps({'train':train,'held':held,'rows':rows},indent=2)+'\n')
