import json
out=[]
for r in json.load(open('studies/4744/out/reference.json')):
 out.append(dict(profile=r['profile'],tables=[dict(table=x['table'],groups=x['result']['groups'],consumedBytes=x['result']['position']) for x in r['tables']]))
for r in json.load(open('studies/4739/out/reference.json')):
 out.append(dict(profile=r['profile'],tables=[dict(table=r['table'],groups=r['receipt']['groups'],consumedBytes=r['receipt']['position'])]))
print(json.dumps(out,separators=(',',':')))
