import hashlib,json,pathlib,sys
import tiledb
base=pathlib.Path(sys.argv[1]);actual=json.load(open(sys.argv[2]));ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
def sha(b):return hashlib.sha256(b).hexdigest()
rows=[]
for kind in ('dense','sparse'):
 for i in actual[kind]:
  ts=i['timestamp'];p=base/kind/str(ts)
  with tiledb.open(str(p),'r',ctx=ctx) as a:
   d=a[:]
   if kind=='dense':digest=sha(d['v'].tobytes());assert digest==i['array_sha']
   else:
    values={(int(x),int(y)):int(v) for x,y,v in zip(d['x'],d['y'],d['v'])};digest=sha(json.dumps(sorted(values.items())).encode());assert digest==i['sha'] and len(values)==i['cells']
  rows.append(dict(kind=kind,timestamp=ts,sha=digest))
print(json.dumps(rows,indent=2))
