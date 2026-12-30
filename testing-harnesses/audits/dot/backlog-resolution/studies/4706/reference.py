import pathlib,sys,json,hashlib
# Reuse independent reference grammar, not native code.
s=pathlib.Path('studies/4704/reference.py').read_text();ns={};exec(s[:s.index('out=[]\nfor r in src[\'rows\']:')],ns)
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4703/out/source.json'));rows=[]
for r in src['rows']:
 p=root/r['profile'];records,fr=ns['logs']((p/(p/'CURRENT').read_text().strip()).read_bytes());edits=[ns['edit'](b) for b in records];wals=[]
 for f in r['files']:
  if not f['name'].endswith('.log'):continue
  rec,_=ns['logs']((p/f['name']).read_bytes());bs=[]
  for b in rec:
   es=ns['batch'](b);bs.append(dict(sequence=es[0][0][1] if es else 0,count=len(es),sha=hashlib.sha256(b).hexdigest(),entries=[dict(sequence=seq,type=t,key=k.hex(),valueBytes=len(v),valueSHA=hashlib.sha256(v).hexdigest() if t else '') for (k,seq,t),v in es]))
  wals.append(dict(name=f['name'],batches=bs))
 rows.append(dict(profile=r['profile'],manifest=(p/'CURRENT').read_text().strip(),edits=edits,wals=wals))
print(json.dumps(dict(rows=rows),separators=(',',':')))
