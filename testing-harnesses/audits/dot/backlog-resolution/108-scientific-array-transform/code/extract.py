from pathlib import Path
import hashlib,numpy as np,sys
from scipy.io import netcdf_file
import h5py
root=Path(sys.argv[1]);out=Path(sys.argv[2]);out.mkdir(exist_ok=True)
def panels(name,data):
    a=np.ascontiguousarray(data)
    if a.dtype.byteorder=='>':
        a=a.byteswap().view(a.dtype.newbyteorder('<'))
    assert a.dtype.itemsize in (2,4,8)
    raw=a.tobytes()
    width=a.shape[-1]
    n=min(len(raw)//2,4<<20)
    stride=width*a.dtype.itemsize
    n=(n//stride)*stride
    for label,off in [('dev',0),('hold',len(raw)-n)]:
        p=out/f'{name}-{label}-{a.dtype.itemsize}-{width}.bin'
        b=raw[off:off+n];p.write_bytes(b)
        print(name,label,'shape',a.shape,'dtype',a.dtype.str,'offset',off,'bytes',len(b),'sha256',hashlib.sha256(b).hexdigest())
with netcdf_file(root/'air_temperature.nc','r',mmap=False) as f:
    panels('ncep-air',f.variables['air'].data)
with netcdf_file(root/'rasm.nc','r',mmap=False) as f:
    panels('rasm-tair',f.variables['Tair'].data)
with h5py.File(root/'ersstv5.nc','r') as f:
    print('ersstv5 variables',[(k,v.shape,str(v.dtype)) for k,v in f.items() if isinstance(v,h5py.Dataset)])
    panels('ersst-sst',f['sst'][...])
print('numpy',np.__version__,'h5py',h5py.__version__)
