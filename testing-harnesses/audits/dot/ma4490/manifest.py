from pathlib import Path
from hashlib import sha256
import sys,json
index,folder=map(Path,sys.argv[1:])
all={}
for i in map(json.loads,index.read_text().splitlines()):
 p=folder/(i['variant']+'.'+i['format'])
 b=p.read_bytes()
 assert len(b)==i['size'] and sha256(b).hexdigest()==i['sha256']
 all[(i['variant'],i['format'])]={'Path':str(p.resolve()),'Sha':i['sha256'],'Size':i['size']}
out=[]
for change in ('update-single','update-scattered','append-tail'):
 for ext in ('parquet','vortex'):
  out.append(dict(Shape=change,Layout=ext,Old=[all['base',ext]],Current=[all[change,ext]]))
print(json.dumps(out))
