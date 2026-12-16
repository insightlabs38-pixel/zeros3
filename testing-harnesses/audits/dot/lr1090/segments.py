#!/usr/bin/env python3
"""Locate genuine single-field HTTP ranges across Vortex releases."""
from collections import defaultdict
from hashlib import sha256
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
import json,re,sys,threading

import vortex as vx

root=Path(sys.argv[1])
variants=("base","update-single","update-scattered","append-tail")
raw={key:(root/f"{key}.vortex").read_bytes() for key in variants}
log=defaultdict(list)
lock=threading.Lock()
class Range(BaseHTTPRequestHandler):
    protocol_version="HTTP/1.1"
    def log_message(self,*a):pass
    def do_HEAD(self):self.read_obj(False)
    def do_GET(self):self.read_obj(True)
    def read_obj(self,body):
        checkpoint=self.path.strip("/").split("/")[0]
        version=checkpoint.split(".")[0]
        f=raw[version]
        r=self.headers.get("Range")
        a,b=0,len(f)
        if r:
            m=re.fullmatch(r"bytes=(\d*)-(\d*)",r)
            assert m,r
            start,end=m.groups()
            if start:a=int(start);b=min(b,int(end)+1) if end else b
            else:a=max(0,b-int(end))
        self.send_response(206 if r else 200)
        self.send_header("Accept-Ranges","bytes")
        self.send_header("Content-Length",str(b-a))
        if r:self.send_header("Content-Range",f"bytes {a}-{b-1}/{len(f)}")
        self.end_headers()
        if body:self.wfile.write(f[a:b])
        with lock:
            if body:log[checkpoint].append((a,b))
cols=[0,1,2,7,16,31,48,63,64,65,66,79,96,111,126,127]
h=ThreadingHTTPServer(("127.0.0.1",0),Range)
r=threading.Thread(target=h.serve_forever,daemon=True);r.start()
try:
    origin="http://127.0.0.1:%s"%h.server_port
    remote=vx.store.HTTPStore(origin,client_options={"allow_http":True})
    for q in variants:
        local=vx.open(str(root/f'{q}.vortex'))
        for c in cols:
            tag=f"{q}.{c}.vortex"
            n=f"feature_{c:03}"
            v=vx.open(tag,store=remote)
            with lock:
                cutoff=len(log[tag])
            assert v.to_arrow(projection=[n]).read_all().equals(local.to_arrow(projection=[n]).read_all())
            with lock:
                leaf=log[tag][cutoff:]
            assert leaf
            print(json.dumps(dict(variant=q,col=c,leaf=sorted(leaf),
                    sizes=[y-x for x,y in sorted(leaf)],
                    shas=[sha256(raw[q][x:y]).hexdigest() for x,y in sorted(leaf)])),flush=True)
finally:
    h.shutdown();h.server_close();r.join()
