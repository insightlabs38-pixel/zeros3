from pathlib import Path
import io,gzip, numpy as np, sys, hashlib, zipfile
root=Path(sys.argv[1]); out=Path(sys.argv[2]); out.mkdir(exist_ok=True)
print('numpy', np.__version__, 'python', sys.version)
for phase in ('dev','hold'):
    dt={'ersst':'<f4','ncep':'<i2','rasm':'<f8'}
    arrays={}
    for kind,dtype in dt.items():
        p=next(root.glob(f'{kind}-*-{phase}-*.bin'))
        b=p.read_bytes(); a=np.frombuffer(b,dtype=dtype)
        assert a.tobytes()==b
        arrays[kind]=a
        print('source',p.name,len(b),hashlib.sha256(b).hexdigest(),dtype)
    # NumPy producer writes actual standard compressed archive members.
    p=out/f'{phase}-scientific.npz'
    np.savez_compressed(p,**arrays)
    with np.load(p) as stored:
        for k,a in arrays.items(): assert stored[k].tobytes()==a.tobytes()
    print('npz',p.name,p.stat().st_size,hashlib.sha256(p.read_bytes()).hexdigest())
    # Actual CPython gzip producer over NumPy's true .npy bit representation.
    for kind in ('ersst','rasm'):
        buf=io.BytesIO(); np.save(buf,arrays[kind],allow_pickle=False)
        p=out/f'{kind}-{phase}.npy.gz'
        q=gzip.compress(buf.getvalue(),compresslevel=6,mtime=0);p.write_bytes(q)
        assert gzip.decompress(q)==buf.getvalue()
        print('gzip',p.name,p.stat().st_size,hashlib.sha256(q).hexdigest(),'plain',hashlib.sha256(buf.getvalue()).hexdigest())
