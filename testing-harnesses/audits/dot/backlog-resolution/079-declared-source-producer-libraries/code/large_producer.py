import hashlib, io, sys
from pathlib import Path
import numpy as np
from source_producer import write_uniform_npy
root=Path(sys.argv[1]);d=root/"python-large-64MiB"
shape=(4096,4096);a=np.random.Generator(np.random.PCG64DXSM(791));b=np.random.Generator(np.random.PCG64DXSM(791))
r=write_uniform_npy(d,a,shape,dtype="<f4",block_elements=262143)
h=hashlib.sha256()
header=io.BytesIO()
np.lib.format.write_array_header_1_0(header,{"descr":"<f4","fortran_order":False,"shape":shape})
with (d/r["data"]).open("rb") as f:
    hd=header.getvalue();assert f.read(len(hd))==hd;h.update(hd)
    left=shape[0]*shape[1]
    while left:
        n=min(left,131072);want=b.random(n,dtype=np.float32).tobytes();assert f.read(len(want))==want;h.update(want);left-=n
    assert f.read(1)==b""
assert h.hexdigest()==r["sha256"]
assert np.array_equal(a.random(100,dtype=np.float32),b.random(100,dtype=np.float32))
print("exact independent streaming producer",r)
