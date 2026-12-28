import pathlib,sys,json,hashlib,tiledb,numpy as np,math
root=pathlib.Path(sys.argv[1]);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));n=1025;idx=np.arange(n,dtype='i4')
with tiledb.open(sys.argv[2],'r',timestamp=3000,ctx=ctx) as a:d=a[:]
base=np.asarray(d['v'][:n],dtype='i2');obj=np.array([None if i<512 or i==1024 or (512<=i<1024 and i%7==0) else int(v) for i,v in enumerate(base)],dtype=object);label=np.array([b'' if i<512 or i%3==0 else ('l%04d'%i).encode() for i in range(n)],dtype=object);f=base.astype('f8')/100;f[0]=np.nan;f[17]=np.inf;f[33]=-np.inf;f[515]=np.nan;f[1024]=np.nan
attrs=[tiledb.Attr(name='v',dtype=np.int16,nullable=True,ctx=ctx),tiledb.Attr(name='label',dtype='ascii',var=True,ctx=ctx),tiledb.Attr(name='float',dtype=np.float64,ctx=ctx)];dim=tiledb.Dim(name='row',domain=(0,n-1),tile=512,dtype=np.int32,ctx=ctx);sc=tiledb.ArraySchema(domain=tiledb.Domain(dim,ctx=ctx),attrs=attrs,sparse=True,capacity=512,ctx=ctx);tiledb.Array.create(str(root),sc,ctx=ctx)
with tiledb.open(str(root),'w',timestamp=1000,ctx=ctx) as a:a[idx]={'v':obj,'label':label,'float':f}
with tiledb.open(str(root),'r',timestamp=1000,ctx=ctx) as a:
 r=a[:];val=[None if np.ma.is_masked(x) else int(x) for x in r['v']];assert val==obj.tolist() and list(r['label'])==list(label) and np.array_equal(r['float'],f,equal_nan=True)
rows=[]
for i in range(0,n,512):
 v=val[i:i+512];non=[x for x in v if x is not None];l=label[i:i+512];fv=f[i:i+512];rows.append(dict(cells=len(v),nonnull=len(non),nulls=len(v)-len(non),min=min(non) if non else None,max=max(non) if non else None,sum=sum(non),label_min=min(l).decode(),label_max=max(l).decode(),float_values_hex=fv.astype('<f8').tobytes().hex(),float_nan=int(np.isnan(fv).sum()),float_posinf=int(np.isposinf(fv).sum()),float_neginf=int(np.isneginf(fv).sum())))
print(json.dumps(dict(root=str(root),rows=rows),indent=2))
