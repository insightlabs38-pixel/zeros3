"""Exact scientific array content vs physical HDF5 chunk-index and fetch geometry.
Instrument actual HDF5 file callbacks; no cloud latency or physical-device claim.
"""
from pathlib import Path
import hashlib,io,json,os,sys,time
import h5py,numpy as np
sha=lambda b:hashlib.sha256(b).hexdigest()
src=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
with h5py.File(src,'r') as f:
    x=f['air'][:];d=f['air'];print(json.dumps({'hdf5_version':h5py.version.hdf5_version,'source_sha':sha(src.read_bytes()),'array_sha':sha(x.tobytes()),'shape':x.shape,'dtype':x.dtype.str,'chunks':d.chunks,'compression':d.compression,'compression_opts':d.compression_opts,'shuffle':d.shuffle,'libver':f.libver}))
    kw={'compression':d.compression,'compression_opts':d.compression_opts,'shuffle':d.shuffle,'fletcher32':d.fletcher32}
    chunks=d.chunks;attrs=dict(d.attrs)
arms={'original':src}
for label,lib,meta,chunk in [('earliest','earliest',2048,chunks),('latest','latest',2048,chunks),('latest-meta1m','latest',1<<20,chunks),('latest-wide','latest',1<<20,(64,25,53))]:
    p=out/(label+'.h5')
    with h5py.File(p,'w',libver=lib,meta_block_size=meta) as f:
        d=f.create_dataset('air',data=x,chunks=chunk,**kw)
        for k,v in attrs.items():d.attrs[k]=v
    arms[label]=p
class Meter:
    def __init__(self,path):
        self.f=path.open('rb');self.req=[]
    def read(self,n=-1):
        off=self.f.tell();b=self.f.read(n);self.req.append((off,len(b)));return b
    def readinto(self,b):
        off=self.f.tell();n=self.f.readinto(b);self.req.append((off,n));return n
    def seek(self,*a):return self.f.seek(*a)
    def tell(self):return self.f.tell()
    def flush(self):return self.f.flush()
    def close(self):self.f.close()
def stats(req):
    used=[(a,a+n) for a,n in req if n>0];r={'requests':len(used),'returned':sum(b-a for a,b in used),'first64KiB':sum(max(0,min(b,65536)-a) for a,b in used if a<65536)}
    for w in (4096,65536,1<<20):
        pages=set()
        for a,b in used:pages.update(range(a//w,(b-1)//w+1))
        r[str(w)+'_unique_pages']=len(pages)
    r['span']=max((b for a,b in used),default=0)
    return r
rng=np.random.default_rng(2343);random_ids=rng.choice(x.shape[0],64,replace=False)
cases={'metadata':[], 'planes':[ (int(i),slice(None),slice(None)) for i in (0,365,1460,2919)],'station':[(slice(0,365),slice(2,5),slice(7,10)),(slice(730,1095),slice(17,20),slice(21,24))],'random64':[(int(i),slice(8,10),slice(20,23)) for i in random_ids],'full':[(slice(None),slice(None),slice(None))]}
for label,p in arms.items():
    with h5py.File(p,'r') as f:
        d=f['air'];assert np.array_equal(d[:],x) and d.dtype==x.dtype and dict(d.attrs)==attrs
        # Actual native allocated chunk locations, not simulated indexes.
        offsets=[d.id.get_chunk_info(i).byte_offset for i in range(d.id.get_num_chunks())]
        print(json.dumps({'layout':label,'file_sha':sha(p.read_bytes()),'bytes':p.stat().st_size,'allocated':p.stat().st_blocks*512,'chunks':d.chunks,'actual_chunks':len(offsets),'min_chunk_offset':min(offsets),'max_chunk_offset':max(offsets),'array_sha':sha(d[:].tobytes())}))
    for cfg in ('default','disabled'):
        for case,sel in cases.items():
            for rep in range(3):
                meter=Meter(p);start=time.monotonic_ns()
                with h5py.File(meter,'r',**({'rdcc_nbytes':0} if cfg=='disabled' else {})) as f:
                    d=f['air'];assert d.shape==x.shape and d.dtype==x.dtype and dict(d.attrs)==attrs
                    opening=stats(meter.req);meter.req.clear()
                    t0=time.monotonic_ns();h=hashlib.sha256();n=0
                    for q in sel:
                        a=d[q];b=x[q];assert np.array_equal(a,b);h.update(a.tobytes());n+=a.nbytes
                    elapsed=time.monotonic_ns()-t0;res=stats(meter.req)
                meter.close()
                print(json.dumps({'layout':label,'cache':cfg,'case':case,'rep':rep,'opening':opening,'reads':res,'logical_result':n,'result_sha':h.hexdigest(),'open_ns':t0-start,'read_ns':elapsed}))
