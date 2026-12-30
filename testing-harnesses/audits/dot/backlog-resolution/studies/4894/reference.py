import json,collections,hashlib,struct
out=[]
for label,ref in [('small','studies/4879/out/hnsw.json'),('lifecycle','studies/4882/out/hnsw.json')]:
 for a in json.load(open(ref)):
  n={(x['block'],x['lp']):x for x in a['records'] if x['kind']=='element'};e={(x['block'],x['lp']):x for x in a['records'] if x['kind']=='neighbor'};m=a['meta']['m'];active={k for k,v in n.items() if not v['deleted'] and v['heap']};entry=(a['meta']['entryBlock'],a['meta']['entryLP']);layers={};rawSlots=0;edgeCount=0
  for k in sorted(active):
   x=n[k];y=e[tuple(x['neighbor'])];assert x['version']==y['version'] and len(y['edges'])==(x['level']+2)*m
   for level in range(x['level']+1):
    start=(x['level']-level)*m;width=m if level else m*2;chunk=y['edges'][start:start+width];rawSlots+=len(chunk);edge=[]
    for z in chunk:
     target=tuple(z)
     if target==(0xffffffff,0):break
     assert target in active and n[target]['level']>=level,(a['stage'],k,level,target)
     edge.append(target)
    layers[k,level]=edge;edgeCount+=len(edge)
  reached=set();todo=[entry]
  while todo:
   k=todo.pop()
   if k in reached:continue
   reached.add(k);todo.extend(layers.get((k,0),[]))
  h=hashlib.sha256()
  for (k,level),edges in sorted(layers.items()):h.update(struct.pack('<IHBH',k[0],k[1],level,len(edges)));h.update(b''.join(struct.pack('<IH',*e) for e in edges))
  out.append(dict(label=label,stage=a['stage'],sourceSHA=a['sourceSHA'],sourceBytes=a['sourceBytes'],active=len(active),layers=len(layers),rawSlots=rawSlots,edges=edgeCount,reachable=len(reached),sha=h.hexdigest()))
print(json.dumps(out,separators=(',',':')))
