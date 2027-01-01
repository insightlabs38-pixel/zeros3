from pathlib import Path
import sys,random,json,hashlib
sys.path.insert(0,str(Path('studies/5245').resolve()))
from produce import source
r=json.load(open('studies/5245/out/reference.json'));prior=json.load(open('studies/5249/out/actual.json'))
for x in r:
 label=x['label'];a=source('<u4'if label.startswith('u32')else'<u8');positions=[tuple(q['pos'])for q in x['queries']]
 rr=random.Random(5249);cluster=[(rr.randrange(3),rr.randrange(5),31+rr.randrange(7))for _ in range(96)];repeat=positions[:12]*8
 for k,ps in [('official64',positions),('cluster96',cluster),('repeat96',repeat)]:
  values=[int(a[p+(0,)])for p in ps];digest=hashlib.sha256(b''.join(v.to_bytes(8,'little')for v in values)).hexdigest()
  assert all(t['identity']==digest for t in prior if t['label']==label and t['kind']==k)
  print(json.dumps(dict(label=label,kind=k,positions=ps,values=values,identity=digest),separators=(',',':'),sort_keys=True))
