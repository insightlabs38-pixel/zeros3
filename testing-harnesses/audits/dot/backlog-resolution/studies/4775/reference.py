import json
out=[]
for a in json.load(open('studies/4774/out/reference.json')):
 opts=[]
 for x in a['options']:
  t=x['value']['type']['id'];v=x['value']['value'];o=dict(name=x['key'],typeID=t,null=v is None)
  if v is not None:o[{10:'bool',11:'signed',12:'signed',13:'signed',14:'signed',25:'string',28:'unsigned',29:'unsigned',30:'unsigned',31:'unsigned'}[t]]=v
  opts.append(o)
 out.append(dict(profile=a['profile'],file=a['file'],lane=a['lane'],sourceSHA=a['sourceSHA'],index=dict(name=a['index'],root=a['root'],allocators=a['allocators'],options=opts)))
print(json.dumps(out,separators=(',',':')))
