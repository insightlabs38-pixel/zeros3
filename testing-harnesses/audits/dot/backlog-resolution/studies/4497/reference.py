"""Original valid HDF5 metadata fixture reconciliation with independently parsed legacy directory."""
import json,pathlib,sys,hashlib,struct,math,itertools,traceback
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4485/reference.py').read_text();code=s[s.index('def parse_legacy'):s.index('M=(1<<32)')];code=code.replace("assert layout[0]==3 and layout[1]==2 and layout[2]==rank+1","assert layout[0] in (1,2,3);assert (layout[1],layout[2])==((2,rank+1) if layout[0]==3 else (rank+1,2));apos=3 if layout[0]==3 else 8;dpos=apos+8").replace("layout[3:11]","layout[apos:apos+8]").replace("layout[11+4*i:15+4*i]","layout[dpos+4*i:dpos+4*i+4]");exec(code)
rows=[]
for q in json.load(open('studies/4494/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];results=[]
 for d in q['datasets']:
  try:r=parse_legacy(b,d['path'])
  except AssertionError as e:
   frame=traceback.extract_tb(e.__traceback__)[-1];results.append(dict(path=d['path'],status='held',line=frame.lineno));continue
  for key in ('shape','chunk'):assert r[key]==d[key]
  assert r['bits']==d['elementBytes']*8 and r['filters']==[{k:f[k] for k in ('id','flags','params')} for f in d['filters']]
  assert r['chunks']==[{k:c[k] for k in ('coordinates','offset','wireBytes','wireSHA','mask')} for c in d['chunks']]
  results.append(dict(path=d['path'],status='exact',objectHeader=r['objectHeader'],shape=r['shape'],chunk=r['chunk'],params=r['filters'],chunks=r['chunks']))
 rows.append(dict(file=q['file'],fileSHA=q['fileSHA'],datasets=results))
allr=[d for q in rows for d in q['datasets']]
print(json.dumps(dict(rows=rows,exact=sum(r['status']=='exact' for r in allr),held=sum(r['status']=='held' for r in allr),chunks=sum(len(r.get('chunks',[])) for r in allr)),separators=(',',':')))
