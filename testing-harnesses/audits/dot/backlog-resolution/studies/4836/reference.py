import pathlib,sys,json
m=json.load(open('studies/4834/out/reference.json'));out=[]
for a in m:
 records=a['records'];queries=[]
 for label,selected in [('all',records),('first16',records[:16]),('stride7',records[::7]),('last32',records[-32:])]:
  prior=None;reads=0;full=0
  for r in selected:
   for p in r['parts']:
    full+=1
    if p['block']!=prior:reads+=1;prior=p['block']
  queries.append(dict(label=label,records=len(selected),physical=reads*8192,uncached=full*8192))
 out.append(dict(name=a['name'],queries=queries))
print(json.dumps(out,separators=(',',':')))
