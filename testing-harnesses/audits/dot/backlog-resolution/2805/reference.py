"""Actual HDF5 VDS producer + independent NumPy oracle on a pinned owned data fixture."""
from pathlib import Path
import hashlib,json,os,sys,time
import h5py,numpy as np
sha=lambda b:hashlib.sha256(b).hexdigest()
source=Path(sys.argv[1]).resolve()
out=Path(sys.argv[2]).resolve();out.mkdir(exist_ok=True)
with h5py.File(source,'r') as f:
    d=f['air'];x=d[:];chunks=d.chunks;opts=dict(compression=d.compression,compression_opts=d.compression_opts,shuffle=d.shuffle,fletcher32=d.fletcher32)
assert x.shape==(2920,25,53) and x.dtype==np.int16
print(json.dumps(dict(source_sha=sha(source.read_bytes()),array_sha=sha(x.tobytes()),hdf5=h5py.version.hdf5_version,h5py=h5py.__version__,shape=x.shape,chunks=chunks)))
os.chdir(out)
parts=np.array_split(x,4,axis=0);paths=[]
for i,a in enumerate(parts):
    path=Path(f"source-{i}.h5");paths.append(path)
    with h5py.File(path,"w",libver="latest") as f:
        f.create_dataset("air",data=a,chunks=tuple(min(c,n) for c,n in zip(chunks,a.shape)),**opts)
    print(json.dumps(dict(kind="source",name=path.name,sha=sha(path.read_bytes()),file_bytes=path.stat().st_size,allocated=path.stat().st_blocks*512)))
fill=np.int16(-32000)
def make(name,mapping):
    layout=h5py.VirtualLayout(shape=x.shape,dtype=x.dtype)
    if mapping=="concat":
        at=0
        for p,a in zip(paths,parts):
            src=h5py.VirtualSource(p.name,"air",shape=a.shape)
            layout[at:at+len(a),:,:]=src[:,:,:];at+=len(a)
    elif mapping=="interleave":
        for i,(p,a) in enumerate(zip(paths,parts)):
            src=h5py.VirtualSource(p.name,"air",shape=a.shape)
            layout[i::4,:,:]=src[:,:,:]
    elif mapping=="missing":
        at=0
        for i,a in enumerate(parts):
            p="absent-owned.h5" if i==2 else paths[i].name
            src=h5py.VirtualSource(p,"air",shape=a.shape)
            layout[at:at+len(a),:,:]=src[:,:,:];at+=len(a)
    else:raise ValueError(mapping)
    with h5py.File(name,"w",libver="latest") as f:f.create_virtual_dataset("air",layout,fillvalue=fill)
def desc(path):
    with h5py.File(path,"r") as f:
        d=f["air"];assert d.is_virtual
        rows=[]
        for m in d.virtual_sources():
            v,ss=m.vspace,m.src_space
            def selection(s):
                return dict(type=int(s.get_select_type()),n=int(s.get_select_npoints()),bounds=[list(z) for z in s.get_select_bounds()] if s.get_select_type() not in (h5py.h5s.SEL_ALL,h5py.h5s.SEL_NONE) else None)
            rows.append(dict(file=m.file_name,dataset=m.dset_name,virtual=selection(v),source=selection(ss)))
        return dict(file=str(path),sha=sha(path.read_bytes()),file_bytes=path.stat().st_size,allocated=path.stat().st_blocks*512,storage=int(d.id.get_storage_size()),mappings=rows)
for name in ("concat","interleave","missing"):make(Path(name+".h5"),name)
inter=np.stack(parts,axis=1).reshape(x.shape)
missing=x.copy(); missing[1460:2190]=fill
rng=np.random.default_rng(2805)
queries=[(int(i),slice(2,7),slice(5,12)) for i in rng.choice(len(x),64,replace=False)]
def verify(name,expected):
    path=Path(name+".h5")
    d=desc(path);print(json.dumps(dict(kind="vds",layout=name,**d)))
    times=[]
    for _ in range(3):
        t=time.monotonic_ns()
        with h5py.File(path,"r") as f:
            a=f["air"]
            assert a.dtype==expected.dtype and a.shape==expected.shape
            got=a[:]
            assert np.array_equal(got,expected)
            full_ns=time.monotonic_ns()-t
            h=hashlib.sha256()
            for q in queries:
                p=a[q];assert np.array_equal(p,expected[q]);h.update(p.tobytes())
        times.append(dict(full_ns=full_ns,query_sha=h.hexdigest()))
    print(json.dumps(dict(kind="verified",layout=name,array_sha=sha(expected.tobytes()),times=times)))
for name,e in (("concat",x),("interleave",inter),("missing",missing)):verify(name,e)
# File name binding is mutable; the descriptor itself stays byte-identical.
p=Path("missing.h5");ident=sha(p.read_bytes())
with h5py.File("absent-owned.h5","w",libver="latest") as f:
    f.create_dataset("air",data=parts[2],chunks=tuple(min(c,n) for c,n in zip(chunks,parts[2].shape)),**opts)
assert sha(p.read_bytes())==ident
verify("missing",x)
print(json.dumps(dict(kind="binding",vds_sha=ident,initial_array_sha=sha(missing.tobytes()),later_array_sha=sha(x.tobytes()),descriptor_unchanged=True,authorized_local_fixture_only=True)))
# Candidate direct raw-chunk geometry: count only virtual tiles that are wholly
# in one actual source chunk with identical aligned origin and clipped shape.
# The mapping calculation is a representation boundary, not native aliasing.
def tiles(mapping):
    direct,mixed,total=0,0,0
    ct,cy,cx=chunks
    for t in range(0,x.shape[0],ct):
      for y in range(0,x.shape[1],cy):
       for z in range(0,x.shape[2],cx):
        shape=(min(ct,x.shape[0]-t),min(cy,x.shape[1]-y),min(cx,x.shape[2]-z));total+=1
        if mapping=="concat":
         k=t//730;lt=t-730*k
         good=lt%ct==0 and lt+shape[0]<=730 and min(ct,730-lt)==shape[0]
        else:
         k=t%4;lt=t//4
         good=shape[0]==1 and lt%ct==0 and min(ct,730-lt)==1
        if good:
         with h5py.File(paths[k],"r") as f:
          ds=f["air"];info=ds.id.get_chunk_info_by_coord((lt,y,z));assert info.byte_offset is not None and info.size>0
          exp=(x if mapping=="concat" else inter)[t:t+shape[0],y:y+shape[1],z:z+shape[2]]
          assert np.array_equal(ds[lt:lt+shape[0],y:y+shape[1],z:z+shape[2]],exp)
         direct+=1
        else:mixed+=1
    return dict(mapping=mapping,virtual_tiles=total,actual_exact_single_chunk_geometry=direct,mixed_or_misaligned=mixed)
# This iterates actual data tile identities and checks source chunk offsets.
for name in ("concat","interleave"):print(json.dumps(dict(kind="geometry",**tiles(name))))
