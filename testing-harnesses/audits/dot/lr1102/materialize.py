#!/usr/bin/env python3
"""UCI ISOLET corpus holdout for version retention, not ML or speech identification."""
from pathlib import Path
import hashlib,io,json,subprocess,sys,zipfile
import numpy as np
import pyarrow as pa
import pyarrow.parquet as pq
import vortex as vx

archive,out=map(Path,sys.argv[1:])
assert hashlib.sha256(archive.read_bytes()).hexdigest()=="fe2e0d45f1057d112e051d309070992fc178e7f6922cc7b4e8b2bd310303a053"
out.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(archive) as z:
    source=z.read("isolet1+2+3+4.data.Z")
decoded=subprocess.run(["uncompress","-c"],input=source,check=True,stdout=subprocess.PIPE).stdout
matrix=np.loadtxt(io.BytesIO(decoded),delimiter=",",ndmin=2,max_rows=4352,dtype=np.float32)
assert matrix.shape==(4352,618)
a=matrix[:,:617].copy()
names=[f"feature_{i:03d}" for i in range(a.shape[1])]
def h(b):return hashlib.sha256(b).hexdigest()
def run(name,target):
    t=pa.Table.from_arrays([pa.array(target[:,i]) for i in range(a.shape[1])],names)
    for ext in ("vortex","parquet"):
        p=out/f"{name}.{ext}"
        if ext=="vortex":
            vx.io.write(t,str(p))
            got=vx.open(str(p)).to_arrow().read_all()
        else:
            pq.write_table(t,p,compression="zstd",row_group_size=2048)
            got=pq.read_table(p)
        assert got.equals(t),(ext,name)
        b=p.read_bytes()
        print(json.dumps(dict(variant=name,format=ext,size=len(b),sha256=h(b),rows=len(t))),flush=True)
base=a[:4096]
run("base",base)
s=base.copy()
s[1024:1152,65]+=np.float32(.015625)
run("update-single",s)
d=base.copy()
for i in range(a.shape[1]):
    d[1024+i:1028+i,i]+=np.float32(.015625)
run("update-scattered",d)
run("append-tail",a)
