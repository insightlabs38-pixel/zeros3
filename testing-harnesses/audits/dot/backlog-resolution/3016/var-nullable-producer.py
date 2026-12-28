import pathlib,sys,shutil,tiledb,numpy as np,json,hashlib
src=pathlib.Path(sys.argv[1]);dest=pathlib.Path(sys.argv[2]);
ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}))
with tiledb.open(str(src),'r',ctx=ctx) as a:
 schema=a.schema
 domain=tiledb.Domain(tiledb.Dim(name='station',dtype='ascii',ctx=ctx),tiledb.Dim(name='row',domain=(0,834),tile=64,dtype=np.int32,ctx=ctx),ctx=ctx)
 replacement=tiledb.ArraySchema(domain=domain,attrs=[tiledb.Attr(name='v',dtype=np.int16,nullable=True,ctx=ctx),tiledb.Attr(name='label',dtype='ascii',var=True,ctx=ctx)],sparse=True,capacity=512,ctx=ctx)
 tiledb.Array.create(str(dest),replacement,ctx=ctx)
with tiledb.open(sys.argv[3],'r',timestamp=3000,ctx=ctx) as a:d=a[:]
# Deterministic actual weather-derived values, varied lengths from coordinates.
n=min(len(d['x']),12000);rows=[]
for i in range(n):
 x,y,v=int(d['x'][i]),int(d['y'][i]),int(d['v'][i]);station=('station-%03d'%y).encode();label=(b'' if i%7==0 else ('x%03d-y%03d-%d'%(x,y,v)).encode()*(1+i%19));rows.append((station,x,v,label,i%5==0))
keys={(s,x) for s,x,*_ in rows};assert len(keys)==n
with tiledb.open(str(dest),'w',timestamp=1000,ctx=ctx) as a:
 a[np.array([r[0] for r in rows],dtype=object),np.array([r[1] for r in rows],dtype=np.int32)]={'v':np.array([None if r[4] else r[2] for r in rows],dtype=object),'label':np.array([r[3] for r in rows],dtype=object)}
with tiledb.open(str(dest),'r',timestamp=1000,ctx=ctx) as a:
 d=a[:];assert len(d['station'])==n;actual={(bytes(s),int(x)):(None if np.ma.is_masked(v) else int(v),bytes(l)) for s,x,v,l in zip(d['station'],d['row'],d['v'],d['label'])}
expected={(s,x):(None if null else v,l) for s,x,v,l,null in rows};assert actual==expected
items=[[s.decode(),x,v,None if l is None else l.decode()] for (s,x),(v,l) in sorted(actual.items())]
files={str(p.relative_to(dest)):[p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest()] for p in dest.rglob('*') if p.is_file()}
print(json.dumps(dict(cells=n,nulls=sum(r[4] for r in rows),empty_labels=sum(not r[3] for r in rows),logical_sha=hashlib.sha256(json.dumps(items).encode()).hexdigest(),items=items,files=files),indent=2))
