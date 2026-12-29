"""Fresh SQLite read-only immutable VFS over verified physical intervals only."""
import pathlib,sys,json,hashlib
sys.path.insert(0,str(pathlib.Path(__file__).resolve().parent.parent/'3919'))
from readonly_vfs import query
sha=lambda b:hashlib.sha256(b).hexdigest()
p=json.load(open(sys.argv[1]));directory=pathlib.Path(sys.argv[2]);sizes={x['file']:x['size']for x in p['files']}
report=[]
for i,c in enumerate(p['results']):
 parts=[]
 for j,r in enumerate(c['ranges']):
  b=(directory/f'{i}-{j}.bin').read_bytes();assert len(b)==r['length'] and sha(b)==r['sha'];parts.append((r['offset'],r['offset']+r['length'],b))
 def guard(a,n):
  for lo,hi,b in parts:
   if lo<=a and a+n<=hi:return b[a-lo:a-lo+n]
  raise IOError('unproved range')
 rows,trace=query(sizes[c['file']],c['sql'],guard);digest=sha(json.dumps(rows,separators=(',',':')).encode())
 assert digest==c['value_sha'] and len(rows)==c['rows'] and len(trace)==c['reads']
 report.append(dict(case=i,name=c['name'],file=c['file'],rows=len(rows),value_sha=digest,selected=sum(b-a for a,b,_ in parts)))
print(json.dumps(report,sort_keys=True,separators=(',',':')))
