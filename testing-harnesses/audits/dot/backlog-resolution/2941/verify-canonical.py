import hashlib,json,pathlib,sys,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);rows=json.load(open(sys.argv[2]))
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
def sha(b):return hashlib.sha256(b).hexdigest()
result=[]
for r in rows:
 t=int(r['file'].split('_')[2]);name={6000:'small',7000:'large',8000:'mixed'}[t]
 selected={}
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:
  if name!='large':
   for i in range(1024):
    k=f'{name}-key-{i:04d}';v=a.meta[k];selected[k]=sha(v.encode('utf-8'))
  if name!='small':
   for i in range(6):
    k=f'{name}-map-{i:02d}';v=a.meta[k];selected['__np_flat_'+k]=sha(np.asarray(v,dtype='<i2').tobytes())
 assert len(selected)==r['selected_count'] and sha(json.dumps(selected,sort_keys=True).encode())==r['selection_sha']
 result.append(dict(file=r['file'],selected_count=len(selected),canonical_sha=sha(json.dumps(selected,sort_keys=True,separators=(',',':')).encode()),physical=r))
print(json.dumps(result,indent=2))
