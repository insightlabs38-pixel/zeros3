import collections,json
p=json.load(open('studies/4766/out/trace.json'));out=[]
for x in p:
 d={}
 for cap in (1,2,4,8,16,32):
  cache=collections.OrderedDict();m=0
  for b in x['Blocks']:
   if b in cache:cache.move_to_end(b)
   else:
    m+=1;cache[b]=None
    if len(cache)>cap:cache.popitem(last=False)
  d[cap]=m*x['Allocation']
 assert d[1]==x['Physical'];out.append(dict(profile=x['Profile'],requests=len(x['Blocks']),unique=len(set(x['Blocks'])),allocation=x['Allocation'],physical=d))
import sys;sys.stdout.write(json.dumps(out,separators=(',',':')))
