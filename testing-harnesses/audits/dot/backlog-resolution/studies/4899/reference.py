import pathlib,sys,json,csv,hashlib,statistics
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4898/out/source.json'));sha=lambda b:hashlib.sha256(b).hexdigest();out=[]
for a in src:
 kind=a['stage'];d=root/kind
 for x in a['files']:assert sha((d/x['file']).read_bytes())==x['sourceSHA']
 settings=[8,16,32,64,128] if kind=='hnsw' else [1,2,4,8,16];rows=[]
 for i in range(4):
  t=list(csv.DictReader(open(d/f'q{i}-exact.csv')));truth={int(x['k']) for x in t};assert len(truth)==32
  truthRank={int(x['k']):float(x['distance']) for x in t};q=[]
  for n in settings:
   v=list(csv.DictReader(open(d/f'q{i}-{n}.csv')));keys=[int(x['k']) for x in v];assert len(keys)==len(set(keys))<=32 and all(float(x['distance'])<=float(y['distance']) for x,y in zip(v,v[1:]))
   q.append(dict(setting=n,returned=len(keys),recall=len(truth.intersection(keys)),keys=keys))
  rows.append(dict(query=i,exact=sorted(truth),panels=q))
 out.append(dict(kind=kind,rows=rows,summary=[dict(setting=n,recalls=[a['panels'][j]['recall'] for a in rows],returned=[a['panels'][j]['returned'] for a in rows]) for j,n in enumerate(settings)]))
print(json.dumps(out,separators=(',',':')))
