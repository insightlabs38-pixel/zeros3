from pathlib import Path
import hashlib,json,sys
import h5py,zarr,numpy as np
from zarr.codecs import ZstdCodec
src=Path(sys.argv[1]);d=Path(sys.argv[2]);d.mkdir(exist_ok=True)
sha=lambda p:hashlib.sha256(p).hexdigest()
with h5py.File(src,'r') as f:x=f['air'][:]
g=zarr.open_group(str(d/'zarr'),mode='w',zarr_format=3)
a=g.create_array('air',data=x,chunks=(64,25,53),compressors=[ZstdCodec(level=3)])
assert a[:].tobytes()==x.tobytes()
rng=np.random.default_rng(2346);rows=[]
def add(l,a,b,c,e,f,h):
 v=x[a:b,c:e,f:h];rows.append({'lane':l,'region':f'{a}:{b},{c}:{e},{f}:{h}','sha':sha(v.tobytes()),'bytes':v.nbytes})
# Exact localized subdivision and independent randomly selected cold cells.
for i in range(96):
 a=(i%8)*64+(i//8%8)*8;c=(i//8%5)*5;f=(i*7)%48
 add('localized',a,a+8,c,c+5,f,f+5)
for _ in range(96):
 a=int(rng.integers(0,len(x)-8));c=int(rng.integers(0,21));f=int(rng.integers(0,49));add('random',a,a+8,c,c+5,f,f+5)
for a in range(0,len(x),64):add('sequential',a,min(a+64,len(x)),0,25,0,53)
for i in range(8):add('tiny',i,i+1,0,1,0,1)
files={str(p.relative_to(d/'zarr')):sha(p.read_bytes()) for p in sorted((d/'zarr').rglob('*')) if p.is_file()}
doc={'source_sha':sha(src.read_bytes()),'full_sha':sha(x.tobytes()),'shape':x.shape,'producer':zarr.__version__,'files':files,'rows':rows}
(d/'manifest.json').write_text(json.dumps(doc,indent=1)+'\n')
print('actual rows',len(rows),'files',len(files),'full',doc['full_sha'])
