import json
out=[]
for name,path in [('switched','studies/4834/out/reference.json'),('continuous','studies/4842/out/reference.json')]:
 m=json.load(open(path));previous=None;reads=0;logical=0;count=0
 for a in m:
  for r in a['records']:
   count+=1
   for p in r['parts']:
    key=(p.get('segment',a['start']),p['block']);logical+=1
    if key!=previous:reads+=1;previous=key
 out.append(dict(label=name,records=count,physical=reads*8192,logical=logical*8192))
print(json.dumps(out,separators=(',',':')))
