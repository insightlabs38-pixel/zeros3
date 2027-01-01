from pathlib import Path
import hashlib,json,sys
out=Path('studies/5268/out');root=Path(sys.argv[1]);root.mkdir(exist_ok=False);rows=json.load(open(out/'producer.json'));res=[]
for x in rows:
 p=root/x['label'];raw=(out/(x['label']+'.header')).read_bytes();assert len(raw)==544 and hashlib.sha256(raw).hexdigest()==x['header_sha']
 with p.open('wb')as f:f.write(raw);f.truncate(x['logical_file_bytes'])
 with p.open('r+b',buffering=0)as f:
  for w in x['writes']:f.seek(w['offset']);f.write(bytes([w['value']]))
  for q in x['queries']:
   i=0;stride=1
   for a,n in zip(q['pos'],x['shape']):i+=a*stride;stride*=n
   f.seek(x['offset']+i);assert f.read(1)==bytes([q['value']])
 s=p.stat();assert s.st_size==x['logical_file_bytes']and s.st_blocks*512<1<<20
 res.append(dict(label=x['label'],logical_file_bytes=s.st_size,allocated_bytes=s.st_blocks*512,header_sha=x['header_sha'],exact_selected=True))
print(json.dumps(res,indent=2,sort_keys=True))
