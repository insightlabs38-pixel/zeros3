import pathlib,sys,json,tiledb,numpy as np,hashlib
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
rows=[]
for file in sys.argv[2:]:
 for item in json.load(open(file)):
  p=root/item['array'];t=item['ts'];expected=item['logical']
  with tiledb.open(str(p),'r',timestamp=t,ctx=ctx) as a:
   if 'metalife' in p.name:
    actual={}
    for k in ('large','rows','station'):
     if k not in a.meta:continue
     v=a.meta[k]
     actual[k]=hashlib.sha256(np.asarray(v,dtype='<i4').tobytes()).hexdigest() if k=='large' else int(v) if isinstance(v,np.integer) else v
   else:actual={k:a.meta[k] for k in ('shared-station','retire') if k in a.meta}
   assert actual==expected,(p,t,actual,expected)
   rows.append(dict(array=p.name,timestamp=t,keys=sorted(actual)))
print(json.dumps(rows,indent=2))
