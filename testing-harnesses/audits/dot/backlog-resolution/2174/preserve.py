"""Encode public checksum database proof receipts exactly; module archives separately reproducible by official proxy."""
from pathlib import Path
import base64,hashlib,json
root=Path('/workspace/scratch/59970b1bf780/zs-theta-modcache/cache/download')
d=Path(__file__).parent
paths=json.loads((d.parent/'2173/inputs.json').read_text())
records=[]
for q in paths:
 if not q['path'].startswith('sumdb/sum.golang.org/'):continue
 p=root/q['path'];b=p.read_bytes()
 assert hashlib.sha256(b).hexdigest()==q['sha256'] and len(b)==q['bytes']
 records.append(dict(**q,base64=base64.b64encode(b).decode()))
(d/'public-proof-records.json').write_text(json.dumps(records,separators=(',',':'))+'\n')
print(len(records),sum(q['bytes'] for q in records))
