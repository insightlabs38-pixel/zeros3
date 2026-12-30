import collections,json,sys
p=json.load(open('studies/4769/out/trace.json'));out=[]
for x in p:
 assert x['Bytes']==len(x['Offsets'])*x['Allocation'];assert all((a-12288)%x['Allocation']==0 for a in x['Offsets']);d={}
 for cap in (1,2,4,8,16,32):
  cache=collections.OrderedDict();m=0
  for b in x['Offsets']:
   if b in cache:cache.move_to_end(b)
   else:
    m+=1;cache[b]=None
    if len(cache)>cap:cache.popitem(last=False)
  d[cap]=m*x['Allocation']
 out.append(dict(profile=x['Profile'],requests=len(x['Offsets']),unique=len(set(x['Offsets'])),allocation=x['Allocation'],original=x['Bytes'],physical=d))
sys.stdout.write(json.dumps(out,separators=(',',':')))
