import json
import copy
import hashlib
import io
from pathlib import Path
import sys
import numpy as np
from source_producer import write_uniform_npy,write_affine_npy

root=Path(sys.argv[1]);root.mkdir(exist_ok=False)
def verify(name, receipt, expected):
    d=root/name
    b=(d/"array.npy").read_bytes()
    f=io.BytesIO();np.save(f,expected,allow_pickle=False)
    assert b==f.getvalue(),name
    assert hashlib.sha256(b).hexdigest()==receipt["sha256"] and len(b)==receipt["bytes"]
    assert np.array_equal(np.load(d/"array.npy",allow_pickle=False),expected)
    print(name,len(b),receipt["sha256"],len((d/"source.json").read_bytes()))
for name,BitGen in [("pcg",np.random.PCG64),("dxsm",np.random.PCG64DXSM),("philox",np.random.Philox)]:
    for dt in ("<f4","<f8"):
        for pre in (0,1,3):
            g=np.random.Generator(BitGen(149))
            if pre:g.random(pre,dtype=np.float32)
            oracle=np.random.Generator(BitGen())
            oracle.bit_generator.state=copy.deepcopy(g.bit_generator.state)
            shape=(117,281)
            case=f"{name}-{dt[-2:]}-pre{pre}"
            receipt=write_uniform_npy(root/case,g,shape,dtype=dt,block_elements=997)
            expected=oracle.random(shape,dtype=np.dtype(dt).type)
            verify(case,receipt,expected)
            assert np.array_equal(g.random(500,dtype=np.float32),oracle.random(500,dtype=np.float32)),case
for dt,start,step,n in [("<i8",-5,17,50001),(">u2",65000,137,80003),("<i2",32760,-513,25559),("<u8",2**64-21,2**64-5,9001),("i1",127,2,25601),("u1",-3,-11,25603)]:
    name="affine-"+dt.replace(">","be").replace("<","le")
    receipt=write_affine_npy(root/name,n,dtype=dt,start=start,step=step,block_elements=389)
    # Independent Python integer oracle, explicitly reduced at width.
    kind=np.dtype(dt);mod=1<<(kind.itemsize*8)
    vals=[(start+i*step)%mod for i in range(n)]
    if kind.kind=="i":vals=[v-mod if v>=mod//2 else v for v in vals]
    verify(name,receipt,np.array(vals,dtype=kind))
# Boundary: small, scalar, header-only and partially buffered Philox shorter than prefix.
for count in [0,1,2,3]:
    name=f"tiny-{count}";g=np.random.Generator(np.random.Philox(5))
    g.random(1,dtype=np.float32); oracle=np.random.Generator(np.random.Philox());oracle.bit_generator.state=copy.deepcopy(g.bit_generator.state)
    r=write_uniform_npy(root/name,g,(count,),dtype="<f4",block_elements=1)
    verify(name,r,oracle.random(count,dtype=np.float32))
try:
    write_affine_npy(root/"affine-lei8",16)
except FileExistsError: print("existing destination refused")
else: raise AssertionError("overwrote existing result")
