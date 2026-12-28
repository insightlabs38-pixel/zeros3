import pathlib,sys,json,hashlib,shutil,numpy as np,tiledb
root=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);shutil.copytree(src,root)
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
with tiledb.open(str(root),'r',timestamp=8000,ctx=ctx) as a:old={k:v for k,v in a.meta.items() if k.startswith(('mixed-key-','mixed-map-'))}
assert len(old)==1030
new={k:(v.copy() if isinstance(v,np.ndarray) else v) for k,v in old.items()}
new['mixed-key-0100']='weather-row-0101'
v=new['mixed-map-00'];v.flat[128]=np.int16(int(v.flat[128])+3)
v=new['mixed-map-05'];v.flat[20000]=np.int16(int(v.flat[20000])-7)
with tiledb.open(str(root),'w',timestamp=9000,ctx=ctx) as a:
 for k in sorted(new):a.meta[k]=new[k]
def hashes(x):return {k:hashlib.sha256(v.tobytes() if isinstance(v,np.ndarray) else v.encode()).hexdigest() for k,v in x.items()}
rows=[]
for t,z in [(8000,old),(9000,new)]:
 with tiledb.open(str(root),'r',timestamp=t,ctx=ctx) as a:actual={k:v for k,v in a.meta.items() if k.startswith(('mixed-key-','mixed-map-'))};assert hashes(actual)==hashes(z)
 p=next(p for p in (root/'__meta').glob(f'__{t}_{t}_*') if p.is_file());b=p.read_bytes()
 rows.append(dict(timestamp=t,file=p.name,wire=len(b),wire_sha=hashlib.sha256(b).hexdigest(),value_sha=hashlib.sha256(json.dumps(hashes(z),sort_keys=True).encode()).hexdigest()))
print(json.dumps(rows,indent=2))
