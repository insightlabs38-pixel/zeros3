import hashlib,json,pathlib,sys,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);rows=json.load(open(sys.argv[2]))
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
def sha(b):return hashlib.sha256(b).hexdigest()
for r in rows:
 t=int(r['file'].split('_')[2]);name={6000:'small',7000:'large',8000:'mixed'}[t]
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:d=dict(a.meta)
 selected={}
 for k,v in d.items():
  if k.startswith(name+'-key-'):selected[k]=sha(v.encode('utf-8'))
  if k.startswith(name+'-map-'):selected['__np_flat_'+k]=sha(np.asarray(v,dtype='<i2').tobytes())
 assert len(selected)==r['selected_count'] and sha(json.dumps(selected,sort_keys=True).encode())==r['selection_sha']
 print(t,len(selected),r['selection_sha'])
