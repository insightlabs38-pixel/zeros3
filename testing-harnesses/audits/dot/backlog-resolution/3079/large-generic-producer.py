import pathlib,sys,shutil,json,hashlib,tiledb,numpy as np
root=pathlib.Path(sys.argv[1]);src=pathlib.Path(sys.argv[2]);shutil.copytree(src,root);ctx=tiledb.Ctx(tiledb.Config({'sm.compute_concurrency_level':2,'sm.io_concurrency_level':2}));
with tiledb.open(str(src),'r',timestamp=3000,ctx=ctx) as a:d=a[:]
# Deterministically dither actual weather values into a controlled large
# high-entropy metadata holdout, not a claim of natural weather distribution.
n=4000000;seed=np.resize(np.asarray(d['v'],dtype='<i2'),n).astype('i4');rng=np.random.default_rng(3079);v=(seed+rng.integers(-32768,32768,n,dtype='i4')).astype('<i2')
with tiledb.open(str(root),'w',timestamp=10000,ctx=ctx) as a:a.meta['large-dithered-weather']=v
with tiledb.open(str(root),'r',timestamp=10000,ctx=ctx) as a:actual=np.asarray(a.meta['large-dithered-weather'],dtype='<i2');assert np.array_equal(actual,v)
f=next(x for x in (root/'__meta').iterdir() if x.is_file() and x.name.startswith('__10000_10000_'));print(json.dumps(dict(file=f.name,wire=f.stat().st_size,wire_sha=hashlib.sha256(f.read_bytes()).hexdigest(),value_sha=hashlib.sha256(v.tobytes()).hexdigest(),cells=n),indent=2))
