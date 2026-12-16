#!/usr/bin/env python3
"""Two-reader append alternative; measure common exact fields, not query times."""
from collections import defaultdict
from hashlib import sha256
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
import json,re,sys,threading,os
import pyarrow as pa
import vortex as vx

root,out=map(Path,sys.argv[1:])
out.mkdir(parents=True,exist_ok=True)
base=vx.open(str(root/"base.vortex")).to_arrow().read_all()
whole=vx.open(str(root/"append-tail.vortex")).to_arrow().read_all()
tail=whole.slice(len(base))
assert pa.concat_tables([base,tail]).equals(whole) and len(tail)==256
path=out/"tail.vortex";vx.io.write(tail,str(path))
assert vx.open(str(path)).to_arrow().read_all().equals(tail)
if os.environ.get("LR1098_MATERIALIZE_ONLY"):
    raise SystemExit(0)
bds={"base":(root/"base.vortex").read_bytes(),"tail":path.read_bytes(),"monolith":(root/"append-tail.vortex").read_bytes()}
stats=defaultdict(list)
lock=threading.Lock()
class P(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def log_message(self,*a):pass
    def do_HEAD(self):self.get(False)
    def do_GET(self):self.get(True)
    def get(self,send):
        k=self.path.rsplit("/",1)[-1]
        name=k.split(".")[0]
        b=bds[name];a,z=0,len(b)
        r=self.headers.get("Range")
        if r:
            m=re.fullmatch(r"bytes=(\d*)-(\d*)",r)
            assert m,r
            lo,hi=m.groups()
            if lo:a=int(lo);z=min(z,int(hi)+1) if hi else z
            else:a=max(0,z-int(hi))
        self.send_response(206 if r else 200)
        self.send_header("Accept-Ranges","bytes")
        self.send_header("Content-Length",str(z-a))
        if r:self.send_header("Content-Range",f"bytes {a}-{z-1}/{len(b)}")
        self.end_headers()
        if send:self.wfile.write(b[a:z])
        with lock:stats[k].append((a,z) if send else None)
h=ThreadingHTTPServer(("127.0.0.1",0),P)
t=threading.Thread(target=h.serve_forever,daemon=True);t.start()
try:
    u=vx.store.HTTPStore("http://127.0.0.1:%d"%h.server_port,client_options={"allow_http":True})
    for shape,k in [("spread",1),("spread",6),("spread",16),("adjacent",6),("adjacent",16),("spread",128)]:
        ids=[i*128//k for i in range(k)] if shape=="spread" else list(range(k))
        cols=[f"feature_{i:03}" for i in ids]
        target=whole.select(cols)
        for arm in ("single","sealed-plus-tail"):
            keys=[f"{q}.{shape}.{k}.vortex" for q in (("monolith",) if arm=="single" else ("base","tail"))]
            got=[vx.open(p,store=u).to_arrow(projection=cols).read_all() for p in keys]
            assert pa.concat_tables(got).equals(target)
            with lock:trace={p:stats[p].copy() for p in keys}
            print(json.dumps(dict(shape=shape,projection=k,arm=arm,
                requests=sum(len(rs) for rs in trace.values()),
                bytes=sum(z-a for rs in trace.values() for (a,z) in filter(None,rs)),ranges=trace)),flush=True)
finally:
    h.shutdown();h.server_close();t.join()
print(json.dumps(dict(base=len(bds["base"]),tail=len(bds["tail"]),whole=len(bds["monolith"]),
  tail_sha=sha256(bds["tail"]).hexdigest())))
