import json,pathlib,hashlib,struct,csv,heapq,os
out=[]
for label,ref,root in [('small','studies/4879/out/hnsw.json',os.getenv('ZS4878_ROOT','/workspace/scratch/59970b1bf780/zs-pg4878')),('lifecycle','studies/4882/out/hnsw.json',os.getenv('ZS4881_ROOT','/workspace/scratch/59970b1bf780/zs-pg4881'))]:
 for a in json.load(open(ref)):
  d=pathlib.Path(root)/a['stage'];p=(d/'hnsw.bin').read_bytes();assert hashlib.sha256(p).hexdigest()==a['sourceSHA'];vr={}
  for x in csv.DictReader(open(d/'visible.csv')):b,l=map(int,x['ctid'][1:-1].split(','));vr[b,l]=int(x['k'])
  truth=[int(x['k']) for x in csv.DictReader(open(d/'query.csv'))];nodes={(x['block'],x['lp']):x for x in a['records'] if x['kind']=='element' and not x['deleted'] and x['heap']};neighbor={(x['block'],x['lp']):x for x in a['records'] if x['kind']=='neighbor'};m=a['meta']['m'];adj={};dist={}
  for k,x in nodes.items():
   b,lp=k;page=p[b*8192:(b+1)*8192];item=struct.unpack_from('<I',page,24+4*(lp-1))[0];off=item&32767;q=page[off:off+(item>>17)];f=struct.unpack_from('<'+'f'*a['meta']['dim'],q,80);wire=struct.pack('>HH',len(f),0)+struct.pack('>'+'f'*len(f),*f);assert hashlib.sha256(wire).hexdigest()==x['wireSHA'];dist[k]=sum((v-1)**2 for v in f);e=neighbor[tuple(x['neighbor'])]['edges']
   for l in range(x['level']+1):
    start=(x['level']-l)*m;width=m if l else 2*m;v=[]
    for t in e[start:start+width]:
     if tuple(t)==(0xffffffff,0):break
     v.append(tuple(t))
    adj[k,l]=v
  def expand(keys):return sorted((dist[k],vr[tuple(t)]) for k in keys for t in nodes[k]['heap'])[:32]
  assert [x[1] for x in expand(nodes)]==truth
  panels=[]
  for ef in [4,8,16,32,64,128,len(nodes)]:
   entry=(a['meta']['entryBlock'],a['meta']['entryLP']);seenAll=set([entry])
   def rank(k):return dist[k],k
   def search(ep,ef,l):
    visited={ep};c=[rank(ep)];best=[rank(ep)]
    while c:
     current=heapq.heappop(c)
     if current>best[-1]:break
     for t in adj[current[1],l]:
      if t in visited:continue
      visited.add(t);seenAll.add(t);candidate=rank(t)
      if len(best)<ef or candidate<best[-1]:
       heapq.heappush(c,candidate);best.append(candidate);best.sort()
       if len(best)>ef:best.pop()
    return [x[1] for x in best]
   for l in range(a['meta']['entryLevel'],0,-1):entry=search(entry,1,l)[0]
   best=search(entry,ef,0);keys=[x[1] for x in expand(best)]
   panels.append(dict(ef=ef,elements=len(best),visits=len(seenAll),pages=len(set(x[0] for x in seenAll)),recall=len(set(keys)&set(truth)),keys=keys,nodes=[list(k) for k in best]))
  out.append(dict(label=label,stage=a['stage'],sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],panels=panels))
print(json.dumps(out,separators=(',',':')))
