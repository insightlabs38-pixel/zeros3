import sys, pathlib, hashlib, json, struct
import numpy as np
import safetensors
src, dest=map(pathlib.Path,sys.argv[1:])
source=dict(safetensors.deserialize(src.read_bytes()))
print("safetensors official package",safetensors.__version__)
for rank in range(4):
    name=f"rank-{rank:05d}-of-00004.safetensors"
    raw=(dest/name).read_bytes()
    got=dict(safetensors.deserialize(raw))
    n=struct.unpack_from("<Q",raw)[0]
    h=json.loads(raw[8:8+n])
    offsets=json.loads(h["__metadata__"]["DCP_SHARDING_INFO"])
    assert got.keys()==source.keys()
    for k,v in source.items():
        assert v["dtype"]=="BF16"
        a=np.frombuffer(v["data"],dtype="<u2").reshape(v["shape"])
        lo,hi=a.shape[1]*rank//4,a.shape[1]*(rank+1)//4
        expected=a[:,lo:hi].tobytes(order="C")
        assert got[k]["dtype"]==v["dtype"] and got[k]["shape"]==[a.shape[0],hi-lo]
        assert bytes(got[k]["data"])==expected
        assert offsets[k]["saved_offsets"]==[0,lo]
    print(name,len(raw),hashlib.sha256(raw).hexdigest(),"official native parser + exact original BF16 bits OK")
