import pathlib,sys,json,struct,csv,hashlib,heapq,math
root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4900/out/reference.json')):
 kind=a['kind'];d=root/kind;p=(d/'index.bin').read_bytes();assert hashlib.sha256(p).hexdigest()==a['sourceSHA'];vr={}
 for x in csv.DictReader(open(d/'visible.csv')):b,l=map(int,x['ctid'][1:-1].split(','));vr[b,l]=int(x['k'])
 vals={};nodes={};adj={};entry=None;lists={};entries={}
 for x in a['records']:
  b,lp=x['block'],x['lp'];k=(b,lp);page=p[b*8192:(b+1)*8192];item=struct.unpack_from('<I',page,24+4*(lp-1))[0];off=item&32767;q=page[off:off+(item>>17)]
  if x['kind']=='element':
   if x['deleted'] or not x['heap']:continue
   dat=72;nodes[k]=x
  elif x['kind']=='neighbor':continue
  else:dat=8
  dim=struct.unpack_from('<H',q,dat+4)[0];f=struct.unpack_from('<'+'f'*dim,q,dat+8);wire=struct.pack('>HH',dim,0)+struct.pack('>'+'f'*dim,*f);assert hashlib.sha256(wire).hexdigest()==x['wireSHA'];vals[k]=f
  if x['kind']=='list':lists[k]=x
  if x['kind']=='entry':entries[k]=x
 if kind=='hnsw':
  nb={(x['block'],x['lp']):x for x in a['records'] if x['kind']=='neighbor'};m=a['meta']['m'];entry=(a['meta']['entryBlock'],a['meta']['entryLP'])
  for k,x in nodes.items():
   edges=nb[tuple(x['neighbor'])]['edges']
   for l in range(x['level']+1):
    start=(x['level']-l)*m;width=m if l else 2*m;v=[]
    for t in edges[start:start+width]:
     if tuple(t)==(0xffffffff,0):break
     assert tuple(t) in nodes;v.append(tuple(t))
    adj[k,l]=v
 panels=[]
 for qi in range(4):
  # SQL expression first evaluates real division then casts into vector f32.
  query=[struct.unpack('<f',struct.pack('<f',((j*(17+qi*11))%37-18)/3))[0] for j in range(1,33)]
  dist={k:sum((x-y)**2 for x,y in zip(v,query)) for k,v in vals.items()}
  exact=list(csv.DictReader(open(d/f'q{qi}-exact.csv')));truth=[int(x['k']) for x in exact]
  if kind=='hnsw':
   def expand(keys):return sorted((dist[k],vr[tuple(t)]) for k in keys for t in nodes[k]['heap'])[:32]
   full=expand(nodes)
  else:full=sorted((dist[k],vr[tuple(x['heap'])]) for k,x in entries.items())[:32]
  assert [x[1] for x in full]==truth,(kind,qi,[x[1] for x in full],truth)
  for x,y in zip(full,exact):assert abs(math.sqrt(x[0])-float(y['distance']))<2e-4
  settings=[8,16,32,64,128] if kind=='hnsw' else [1,2,4,8,16]
  q=[]
  for setting in settings:
   if kind=='hnsw':
    seen={entry}
    def rank(k):return dist[k],k
    def search(ep,width,l):
     visited={ep};c=[rank(ep)];best=[rank(ep)]
     while c:
      cur=heapq.heappop(c)
      if cur>best[-1]:break
      for t in adj[cur[1],l]:
       if t in visited:continue
       visited.add(t);seen.add(t);v=rank(t)
       if len(best)<width or v<best[-1]:
        heapq.heappush(c,v);best.append(v);best.sort()
        if len(best)>width:best.pop()
     return [x[1] for x in best]
    ep=entry
    for l in range(a['meta']['entryLevel'],0,-1):ep=search(ep,1,l)[0]
    z=search(ep,setting,0);top=expand(z);work=len(seen)
   else:
    owners=set(sorted(lists,key=lambda k:(dist[k],k))[:setting]);cand=[(dist[k],vr[tuple(x['heap'])]) for k,x in entries.items() if tuple(x['owner']) in owners];top=sorted(cand)[:32];work=len(cand)
   ours=[x[1] for x in top];actual=[int(x['k']) for x in csv.DictReader(open(d/f'q{qi}-{setting}.csv'))];q.append(dict(setting=setting,keys=ours,producerKeys=actual,ourRecall=len(set(ours)&set(truth)),producerRecall=len(set(actual)&set(truth)),work=work,agreement=len(set(ours)&set(actual))))
  panels.append(dict(query=qi,coords=query,exact=truth,panels=q))
 out.append(dict(kind=kind,sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],queries=panels))
print(json.dumps(out,separators=(',',':')))
