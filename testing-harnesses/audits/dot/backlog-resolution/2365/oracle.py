import argparse,hashlib,json
from pathlib import Path
import numpy as np
p=argparse.ArgumentParser();p.add_argument("input",type=Path);p.add_argument("output",type=Path);args=p.parse_args()
s=(args.input/"source.bin").read_bytes();q=(args.input/"queries.bin").read_bytes();a=np.frombuffer(s,dtype="u1").reshape(-1,784);b=np.frombuffer(q,dtype="u1").reshape(-1,784)
assert a.shape==(10000,784) and b.shape==(25,784)
out=[]
for x in b:
 d=a.astype(np.int32)-x.astype(np.int32);dist=np.einsum("ij,ij->i",d,d,dtype=np.int64)
 assert dist.max()<2**32
 out.append(dist.astype("<u4"))
data=np.concatenate(out).tobytes();args.output.write_text(json.dumps({"source_sha256":hashlib.sha256(s).hexdigest(),"query_sha256":hashlib.sha256(q).hexdigest(),"distance_sha256":hashlib.sha256(data).hexdigest(),"bytes":len(data),"numpy":np.__version__},indent=2)+"\n")
