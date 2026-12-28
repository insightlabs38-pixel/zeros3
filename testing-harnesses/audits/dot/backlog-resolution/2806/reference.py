"""Actual aligned HDF5 virtual collection -> physical-chunk catalog and external Zarr reader."""
from pathlib import Path
import hashlib,json,os,sys,time,zlib,gzip
import h5py,numpy as np,zarr,fsspec
sha=lambda b:hashlib.sha256(b).hexdigest()
source=Path(sys.argv[1]).resolve();out=Path(sys.argv[2]).resolve();out.mkdir(exist_ok=True)
with h5py.File(source,'r') as f:
    d=f['air'];x=d[:];chunks=d.chunks;dtype=d.dtype;fill=d.fillvalue
    assert d.compression=='gzip' and d.shuffle and not d.fletcher32
    level=d.compression_opts
assert x.shape==(2920,25,53) and chunks==(8,5,5) and dtype==np.dtype('<i2')
os.chdir(out)
edges=[0,728,1456,2184,2920]
refs={'.zarray':json.dumps(dict(zarr_format=2,shape=list(x.shape),chunks=list(chunks),dtype=dtype.str,compressor=dict(id='zlib',level=level),fill_value=int(fill),order='C',filters=[dict(id='shuffle',elementsize=dtype.itemsize)],dimension_separator='.'),separators=(',',':')),'.zattrs':'{}'}
vds=h5py.VirtualLayout(shape=x.shape,dtype=dtype)
raw_bytes=0;tiles=0;payload_hash=hashlib.sha256();source_receipts=[]
for i,(a,b) in enumerate(zip(edges,edges[1:])):
    name=f'aligned-{i}.h5'
    with h5py.File(name,'w',libver='latest') as f:
        f.create_dataset('air',data=x[a:b],chunks=chunks,compression='gzip',compression_opts=level,shuffle=True,fillvalue=fill)
    p=Path(name);source_receipts.append(dict(name=name,sha=sha(p.read_bytes()),size=p.stat().st_size,allocated=p.stat().st_blocks*512))
    src=h5py.VirtualSource(name,'air',shape=x[a:b].shape);vds[a:b,:,:]=src[:,:,:]
    with h5py.File(name,'r') as f,p.open('rb') as body:
        d=f['air']
        for j in range(d.id.get_num_chunks()):
            info=d.id.get_chunk_info(j);coord=tuple(info.chunk_offset)
            assert info.byte_offset is not None and info.size>0 and coord[0]%chunks[0]==0
            mask,raw=d.id.read_direct_chunk(coord);assert mask==0 and len(raw)==info.size
            body.seek(info.byte_offset);assert body.read(info.size)==raw
            decomp=zlib.decompress(raw)
            assert len(decomp)==np.prod(chunks)*dtype.itemsize
            unshuffled=np.frombuffer(decomp,dtype=np.uint8).reshape(dtype.itemsize,-1).T.copy().tobytes()
            tile=np.frombuffer(unshuffled,dtype=dtype).reshape(chunks)
            global_coord=(a+coord[0],coord[1],coord[2])
            actual=tuple(slice(c,min(c+k,n)) for c,k,n in zip(global_coord,chunks,x.shape))
            clip=tuple(slice(0,s.stop-s.start) for s in actual)
            expected=np.full(chunks,fill,dtype=dtype);expected[clip]=x[actual]
            assert np.array_equal(tile,expected)
            key='.'.join(str(c//k) for c,k in zip(global_coord,chunks));assert key not in refs
            refs[key]=[name,int(info.byte_offset),int(info.size)]
            raw_bytes+=len(raw);tiles+=1;payload_hash.update(raw)
with h5py.File('aligned-vds.h5','w',libver='latest') as f:f.create_virtual_dataset('air',vds,fillvalue=fill)
with h5py.File('aligned-vds.h5','r') as f:
    d=f['air'];assert d.is_virtual and np.array_equal(d[:],x)
    print(json.dumps(dict(kind='vds',size=Path('aligned-vds.h5').stat().st_size,sha=sha(Path('aligned-vds.h5').read_bytes()),mappings=len(d.virtual_sources()),array_sha=sha(d[:].tobytes()))))
catalog=json.dumps(dict(version=1,refs=refs),sort_keys=True,separators=(',',':')).encode()
Path('catalog.json').write_bytes(catalog)
Path('catalog.json.gz').write_bytes(gzip.compress(catalog,mtime=0))
fs=fsspec.filesystem('reference',fo={'version':1,'refs':refs})
store=zarr.storage.FsspecStore.from_mapper(fs.get_mapper(''),read_only=True)
t=time.monotonic_ns();d=zarr.open_array(store=store,mode='r',zarr_format=2)
got=d[:];elapsed=time.monotonic_ns()-t
assert np.array_equal(got,x) and got.dtype==x.dtype
rng=np.random.default_rng(2806);h=hashlib.sha256()
for i in rng.choice(len(x),64,replace=False):
    q=(int(i),slice(2,7),slice(5,12));a=d[q];assert np.array_equal(a,x[q]);h.update(a.tobytes())
print(json.dumps(dict(kind='catalog',source_sha=sha(source.read_bytes()),sources=source_receipts,tiles=tiles,raw_encoded_bytes=raw_bytes,payload_sequence_sha=payload_hash.hexdigest(),catalog_bytes=len(catalog),catalog_gzip_bytes=Path('catalog.json.gz').stat().st_size,catalog_sha=sha(catalog),external_zarr_array_sha=sha(got.tobytes()),query_sha=h.hexdigest(),external_zarr_full_ns=elapsed,all_exact=True)))
