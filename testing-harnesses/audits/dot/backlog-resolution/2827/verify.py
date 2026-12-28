"""Independent external decoder and actual Zarr/HDF5 array comparison."""
from pathlib import Path
import hashlib,io,json,sys,time
import h5py,numpy as np,zarr,fsspec
p=Path(sys.argv[1]);raw=p.read_bytes()
def parse(raw):
    f=io.BytesIO(raw);assert f.read(4)==b'ZDV1'
    root=f.read(32);assert len(root)==32
    def u():
        x=0
        for i in range(10):
            b=f.read(1)
            if not b:raise ValueError('truncated varint')
            v=b[0];x|=(v&127)<<(7*i)
            if v<128:return x
        raise ValueError('overlong')
    count=u();result={}
    for _ in range(count):
        n=u();key=f.read(n).decode();assert len(key.encode())==n
        length=u();data=f.read(length);assert len(data)==length
        assert f.read(32)==hashlib.sha256(data).digest()
        assert key not in result
        result[key]=data
    assert not f.read(1)
    return root,result
t=time.perf_counter();root,refs=parse(raw);elapsed=time.perf_counter()-t
assert len(refs)==20077
for bad in [raw[:-1],raw[:-32],raw+b'!']:
    try:parse(bad)
    except (AssertionError,ValueError,UnicodeDecodeError):pass
    else:raise AssertionError('incomplete/trailing stream accepted')
fs=fsspec.filesystem('memory')
for k,v in refs.items():fs.pipe_file('view/'+k,v)
store=zarr.storage.FsspecStore.from_mapper(fs.get_mapper('view'),read_only=True)
d=zarr.open_array(store=store,mode='r',zarr_format=2)
with h5py.File(sys.argv[2],'r') as f:expected=f['air'][:]
t=time.perf_counter();got=d[:];dt=time.perf_counter()-t
assert np.array_equal(got,expected)
rng=np.random.default_rng(2825)
for _ in range(64):
    a=int(rng.integers(0,expected.shape[0]-3));b=int(rng.integers(0,expected.shape[1]-2));c=int(rng.integers(0,expected.shape[2]-5))
    assert np.array_equal(d[a:a+3,b:b+2,c:c+5],expected[a:a+3,b:b+2,c:c+5])
print(json.dumps(dict(wire_sha=hashlib.sha256(raw).hexdigest(),root=root.hex(),entries=len(refs),array_bytes=got.nbytes,array_sha=hashlib.sha256(got.tobytes()).hexdigest(),decode_ms=elapsed*1000,zarr_full_ms=dt*1000,exact_queries=64,truncated_trailing_refused=3)))
