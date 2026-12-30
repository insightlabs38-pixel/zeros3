import pathlib,sys,json,hashlib
sha=lambda b:hashlib.sha256(b).hexdigest();root=pathlib.Path(sys.argv[1]);out=[]
for a in json.load(open('studies/4793/out/reference.json')):
 rows=[]
 for r in a['relations']:
  p=(root/a['stage']/r['name']).read_bytes();assert sha(p)==r['sha'];n=len(p);queries=[]
  for off,k in [(0,min(17,n)),(max(0,min(n,8192)-8),min(41,n-max(0,min(n,8192)-8))),(n//2,min(173,n-n//2)),(max(0,n-17),min(17,n)),(n,0)]:
   pages=r['pages'][off//8192:(off+k-1)//8192+1] if k else [];queries.append(dict(offset=off,count=k,sha=sha(p[off:off+k]),pages=len(pages),zeroPages=sum(q['header'] is None for q in pages),physicalBytes=8192*sum(q['header'] is not None for q in pages)))
  rows.append(r|dict(ranges=queries))
 out.append(dict(stage=a['stage'],relations=rows))
print(json.dumps(out,separators=(',',':')))
