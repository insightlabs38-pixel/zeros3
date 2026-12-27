import pathlib,hashlib,json,struct,shutil,os
import blosc2,numpy as np
from scipy.io import netcdf_file
p=pathlib.Path(__file__).parent; src=p.parent/'2093/air_temperature.nc'; assert hashlib.sha256(src.read_bytes()).hexdigest()=='c606b89c35970a2983b914b76df4adbb409003ef34aa7cfd7f582e41f307482b'
with netcdf_file(src,'r',mmap=False) as f: a=np.ascontiguousarray(f.variables['air'].data,dtype='<i2')
b=a.copy();b[100:103,7:10,15:18]=17
cfg=blosc2.CParams(codec=blosc2.Codec.LZ4,clevel=1,nthreads=1,filters=[blosc2.Filter.NOFILTER]*6)
paths=[p/'data/lz4-old.b2nd',p/'data/lz4-new.b2nd']
for q in paths:q.unlink(missing_ok=True)
x=blosc2.asarray(a,chunks=(64,25,53),blocks=(8,25,53),cparams=cfg,storage=blosc2.Storage(urlpath=str(paths[0]),mode='w',contiguous=True));del x
shutil.copy2(*paths); x=blosc2.open(str(paths[1]),mode='a'); x[100:103,7:10,15:18]=17;del x
rows=[]
for q,want in zip(paths,[a,b]):
 x=blosc2.open(str(q),mode='r');assert np.array_equal(x[...],want);raw=q.read_bytes(); h=struct.unpack_from('>I',raw,11)[0];end=h+struct.unpack_from('>Q',raw,39)[0];n=struct.unpack_from('<I',raw,end+12)[0]; idx=blosc2.decompress2(raw[end:end+n]); offs=struct.unpack('<'+'Q'*(len(idx)//8),idx); rows.append(dict(file=q.name,sha=hashlib.sha256(raw).hexdigest(),length=len(raw),dataEnd=end,physical=sorted({h+o for o in offs if o<2**63}),logical=hashlib.sha256(want.tobytes()).hexdigest()));print(rows[-1]['file'],len(raw),len(offs))
(p/'data/manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
