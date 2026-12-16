import json,sys
from pathlib import Path
def load(path):
    out={}
    for row in Path(path).read_text().splitlines():
        x=json.loads(row)
        key=x["fixture"], x["query"], x["profile"]
        assert key not in out
        out[key]=x
    assert len(out)==36
    return out
a,b=map(load,sys.argv[1:])
assert a.keys()==b.keys()
for key in sorted(a):
    x,y=a[key],b[key]
    assert x["output_sha"]==y["output_sha"]
    def meta(r):
        tail=r["layouts"]["end65536"]["demand"]
        m={z:(p["cold_bytes"],p["cold_frames"],p["union_bytes"],p["union_frames"]) for z,p in r["layouts"].items()}
        return r["source_bytes"],r["source_calls"],tail,m
    print(json.dumps(dict(fixture=key[0],query=key[1],profile=key[2],old=meta(x),new=meta(y),
                          identical_trace=x["source"]==y["source"]),separators=(",",":")))
