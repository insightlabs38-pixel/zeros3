import json,re,statistics
from pathlib import Path
s=Path('raw/compact.log').read_text()
assert 'MA3018 exact A errors=24 canceled=12' in s and '\nPASS\n' in s
rows={}
for line in s.splitlines():
 m=re.search(r'MA3018 lane=(true|false) pair=(\d+) arm=(\d+) elapsed=(\d+) canceled=(true|false)',line)
 if not m:continue
 b,p,a,w,c=m.groups();key=(b,int(p),int(a));assert key not in rows
 rows[key]=int(w),c=='true'
assert len(rows)==24
out={}
for b in ('false','true'):
 x,y=([rows[b,p,k] for p in range(6)] for k in (0,1))
 assert not any(c for _,c in x) and all(c for _,c in y)
 out['body' if b=='true' else 'headers']={'old_ns':statistics.median(w for w,_ in x),'new_ns':statistics.median(w for w,_ in y),'paired':statistics.median(b[0]/a[0] for a,b in zip(x,y))}
print(json.dumps(out,indent=2))
