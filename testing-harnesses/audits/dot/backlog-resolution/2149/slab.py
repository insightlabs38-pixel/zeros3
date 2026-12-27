"""Bounded first-axis slab page assembly, same versioned Merkle root."""
import bisect,hashlib,itertools,json,math,shutil,time
from pathlib import Path
import numpy as np,zarr
from scipy.io import netcdf_file
from merkle import Tree,PAGE,sparse_pages,dense
from incremental import DigestTree

def slab(a,root):
    shape=tuple(map(int,a.shape));dt=np.dtype(a.dtype).newbyteorder('<');w=dt.itemsize
    base=Tree(shape,dt,a.fill_value,{})
    state=DigestTree(base);live={};peak=0;decoded=0;physical=0;flushes=0
    chunks=tuple(map(int,a.shards or a.chunks))
    cells=[]
    for f in root.rglob('*'):
        if not f.is_file() or f.name=='zarr.json':continue
        q=str(f.relative_to(root)).split('/')
        if q[0]!='c' or len(q)!=len(shape)+1 or not all(x.isdigit() for x in q[1:]):raise ValueError(str(f))
        cells.append(tuple(map(int,q[1:])))
    assert len(set(cells))==len(cells)
    cells.sort()
    strides=[];n=1
    for x in reversed(shape):strides.insert(0,n);n*=x
    row=math.prod(shape[1:])*w
    def finish(before):
        nonlocal flushes
        for i in sorted(k for k in live if k<before):
            state.update(i,live.pop(i));flushes+=1
    def write(off,b):
        nonlocal peak
        while b:
            i,pos=divmod(off,PAGE);take=min(len(b),PAGE-pos)
            if i not in live:live[i]=bytearray(base.default_page(i));peak=max(peak,len(live))
            live[i][pos:pos+take]=b[:take];off+=take;b=b[take:]
    for slab_index,group in itertools.groupby(cells,key=lambda x:x[0]):
        lo0=slab_index*chunks[0];hi0=min(lo0+chunks[0],shape[0])
        finish(lo0*row//PAGE)
        for c in group:
            lo=tuple(i*j for i,j in zip(c,chunks));hi=tuple(min(i+j,s) for i,j,s in zip(lo,chunks,shape))
            assert all(l<h for l,h in zip(lo,hi))
            cell=np.ascontiguousarray(a[tuple(slice(l,h) for l,h in zip(lo,hi))],dtype=dt);physical+=1;decoded+=cell.nbytes
            for idx in np.ndindex(cell.shape[:-1]):
                off=(sum((l+i)*s for l,i,s in zip(lo[:-1],idx,strides[:-1]))+lo[-1])*w
                write(off,np.ascontiguousarray(cell[idx],dtype=dt).tobytes())
        # At most the final partial logical page may contain later slab bytes.
        finish(hi0*row//PAGE)
        assert len(live)<=1
    finish(base.count+1);assert not live
    return state.root(),dict(physical=physical,decoded=decoded,peak_raw_pages=peak,peak_raw_bytes=peak*PAGE,leaf_hashes=len(state.digests),pages_finalized=flushes,node_visits=state.visits,logical_bytes=base.n)

def run():
    base=Path('/tmp/zs-resume/studies');d=base/'2149';raw=base/'2093/air_temperature.nc'
    assert hashlib.sha256(raw.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
    with netcdf_file(raw,'r',mmap=False) as f:weather=np.ascontiguousarray(f.variables['air'].data[:600],dtype='<i2').reshape(-1)
    wide=np.resize(weather,3*(1<<18)).reshape(3,1<<18)
    for name,c in [('wide-narrow-slab',(1,4096)),('wide-full-slab',(3,1024))]:
        p=d/name
        if p.exists():shutil.rmtree(p)
        zarr.create_array(str(p),data=wide,chunks=c,zarr_format=3,compressors=[zarr.codecs.ZstdCodec(level=1)])
    tests=[('weather-plain',base/'2146/plain'),('weather-sharded',base/'2146/sharded'),('huge-sparse',base/'2143/actual/huge'),('wide-narrow-slab',d/'wide-narrow-slab'),('wide-full-slab',d/'wide-full-slab')]
    rows=[]
    for name,p in tests:
        a=zarr.open_array(str(p),mode='r');t=time.monotonic();root,r=slab(a,p);wall=time.monotonic()-t
        pages,cells,decoded=sparse_pages(a,p);oracle=Tree(a.shape,a.dtype,a.fill_value,pages);assert root==oracle.root() and cells==r['physical'] and decoded==r['decoded']
        if name!='huge-sparse':assert root==dense(a.shape,a.dtype,np.ascontiguousarray(a[...],dtype='<i2').tobytes())
        q=dict(name=name,root=root.hex(),full_map_pages=len(pages),full_map_bytes=len(pages)*PAGE,seconds=wall,**r);rows.append(q);print(json.dumps(q),flush=True)
    assert rows[3]['root']==rows[4]['root']
    (d/'results.json').write_text(json.dumps(rows,indent=2))
if __name__=='__main__':run()
