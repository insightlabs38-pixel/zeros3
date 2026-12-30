import json
out=[]
def geom(q):
 i=0;rows=[]
 for s in q['segments']:
  rows.append(dict(start=i,count=s['count'],codec=s['codec'],block=s['block']['block'],offset=s['block']['offset'],hasByteSize=s['byteSize'] is not None,byteSize=s['byteSize'] or 0));i+=s['count']
 return dict(segments=rows,children=[geom(x) for x in q['children']])
for r in json.load(open('studies/4746/out/reference.json')):
 out.append(dict(profile=r['profile'],tables=[dict(table=t['table'],columns=[dict(rowGroup=c['rowGroup'],column=c['column'],consumed=c['consumed'],receipt=geom(c['receipt'])) for c in t['columns']]) for t in r['tables']]))
for r in json.load(open('studies/4740/out/reference.json')):
 table='strings' if r['profile']=='strings.duckdb' else 'ctrl';out.append(dict(profile=r['profile'],tables=[dict(table=table,columns=[dict(rowGroup=0,column=i,consumed=c['consumed'],receipt=geom(c['receipt'])) for i,c in enumerate(r['columns'])])]))
print(json.dumps(out,separators=(',',':')))
