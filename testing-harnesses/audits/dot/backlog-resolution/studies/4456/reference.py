"""Measured actual physical geometry with deterministic cross-variant access traces."""
import json,collections,random,statistics
index={q['file']:q for q in json.load(open('studies/4441/out/result.json'))['rows'] if q['sourceStudy']==4408}
counts={q['file']:q['count'] for q in json.load(open('studies/4408/out/result.json'))['rows']}
items=[];byfamily=collections.defaultdict(list);byfile=collections.defaultdict(list);sizes={};codes={}
for n in (4443,4451):
 for q in json.load(open(f'studies/{n}/out/result.json'))['rows']:
  fam=q['source'];count=counts[fam];shape=q['shape'];chunk=q['chunk'];pages=index[fam]['variants'][0]['pages']
  for i,p in enumerate(pages):sizes[fam,i]=(p['end']+7)//8-p['bit']//8;codes[fam,i]=p['b']-p['a']
  for c in q['chunks']:
   row,col=c['row'],c['col'];width=min(chunk[1],shape[1]-col);ids=set()
   for j in range(min(chunk[0],shape[0]-row)):
    a=(row+j)*shape[1]+col;b=min(a+width,count)
    if b<=a:continue
    for i,p in enumerate(pages):
     if p['a']<b and p['b']>a:ids.add((fam,i))
   t=dict(id=(n,q['file'],row,col),fam=fam,wire=c['wireBytes'],raw=c['rawBytes'],pages=sorted(ids));items.append(t);byfamily[fam].append(t);byfile[n,q['file']].append(t)
# Preserve the exact receipt's totals before modeling cache behavior.
proof=json.load(open('studies/4455/out/result.json'));assert len(items)==proof['chunks'];assert sum(sum(sizes[k] for k in t['pages']) for t in items)==proof['summary'][0]['reads'];assert sum(t['wire'] for t in items)==proof['targetBytes']
rng=random.Random(4456)
traces={'complete_sequential':items,'uniform_random':[rng.choice(items) for _ in range(10000)]}
traces['family_local']=[];traces['same_target_hot']=[]
for fam,tt in byfamily.items():
 for _ in range(1200):traces['family_local'].append(rng.choice(tt))
 hot=[rng.choice(tt) for _ in range(12)]
 for _ in range(600):traces['same_target_hot'].append(rng.choice(hot) if rng.random()<.85 else rng.choice(tt))
class LRU:
 def __init__(self,limit):self.limit=limit;self.used=0;self.rows=collections.OrderedDict()
 def get(self,key):
  if key not in self.rows:return False
  self.rows.move_to_end(key);return True
 def add(self,key,n):
  if n>self.limit:return
  while self.used+n>self.limit:self.used-=self.rows.popitem(last=False)[1]
  self.rows[key]=n;self.used+=n
rows=[]
for name,trace in traces.items():
 baseline=sum(t['wire'] for t in trace);cold=sum(sum(sizes[k] for k in t['pages']) for t in trace)
 for cap in (0,16<<10,64<<10,256<<10,1<<20):
  for mode in ('compressed_source','decoded_source','target','half_hybrid'):
   a=LRU(cap//2 if mode=='half_hybrid' else cap if mode in ('compressed_source','decoded_source') else 0)
   b=LRU(cap-cap//2 if mode=='half_hybrid' else cap if mode=='target' else 0)
   read=work=recoded=hits=0
   for t in trace:
    if b.get(t['id']):hits+=1;continue
    recoded+=t['raw']
    for k in t['pages']:
     if not a.get(k):
      read+=sizes[k];work+=codes[k];a.add(k,codes[k]*4 if mode in ('decoded_source','half_hybrid') else sizes[k])
     elif mode=='compressed_source':work+=codes[k]
    b.add(t['id'],t['wire'])
   rows.append(dict(trace=name,queries=len(trace),capacity=cap,mode=mode,targetStoredBaseline=baseline,coldSourceRead=cold,sourceRead=read,sourceDecode=work,rawTargetEncode=recoded,targetHits=hits,actualMaxCapacity=cap))
print(json.dumps(dict(rows=rows,geometryChunks=len(items)),separators=(',',':')))
