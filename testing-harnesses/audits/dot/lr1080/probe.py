#!/usr/bin/env python3
"""Measure local HTTP ranges of default Vortex projection; no cloud calls."""
from collections import defaultdict
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
import json,re,sys,threading,os
import numpy as np
import pyarrow as pa
import vortex as vx

def union(intervals):
    merged=[]
    for a,b in sorted(intervals):
        if merged and a<=merged[-1][1]: merged[-1]=(merged[-1][0],max(b,merged[-1][1]))
        else: merged.append((a,b))
    return sum(b-a for a,b in merged)

root=Path(sys.argv[1])
root.mkdir(parents=True,exist_ok=True)
widths=[32,128,512]
all_rows=8192
rng=np.random.default_rng(241081)
arrays=[pa.array(rng.integers(-1024,1024,all_rows,dtype=np.int32)+i) for i in range(max(widths))]
names=['c%03d'%i for i in range(max(widths))]
bodies={}
for w in widths:
    table=pa.Table.from_arrays(arrays[:w],names[:w])
    p=root/f'wide-{w}.vortex'
    vx.io.write(table,str(p))
    bodies[str(w)]=p.read_bytes()
if os.environ.get("LR1080_MATERIALIZE_ONLY"):
    raise SystemExit(0)
traces=defaultdict(list)
lock=threading.Lock()
class Probe(BaseHTTPRequestHandler):
    protocol_version='HTTP/1.1'
    def log_message(self,*args): pass
    def do_HEAD(self): self.serve(True)
    def do_GET(self): self.serve(False)
    def serve(self,head):
        tag=self.path.split('?')[0].split('/')[-1].removesuffix('.vortex')
        raw=bodies[tag.split('-')[0]]
        L=len(raw);a,b=0,L
        r=self.headers.get('Range')
        if r:
            m=re.fullmatch(r'bytes=(\d*)-(\d*)',r)
            assert m,r
            x,y=m.groups()
            if x:a=int(x);b=min(L,int(y)+1) if y else L
            else:a=max(0,L-int(y))
        assert 0<=a<b<=L
        self.send_response(206 if r else 200)
        self.send_header('Content-Length',str(b-a))
        self.send_header('Accept-Ranges','bytes')
        self.send_header('Content-Type','application/octet-stream')
        self.send_header('ETag','"test-stable-fixture"')
        if r:self.send_header('Content-Range',f'bytes {a}-{b-1}/{L}')
        self.end_headers()
        if not head:self.wfile.write(raw[a:b])
        with lock:traces[tag].append((self.command,a,b))
server=ThreadingHTTPServer(('127.0.0.1',0),Probe)
t=threading.Thread(target=server.serve_forever,daemon=True);t.start()
try:
    base='http://127.0.0.1:%d'%server.server_port
    for w in widths:
        for k in (0,1,4,16,w):
            tag=f'{w}-{k}'
            q=vx.open(f'{tag}.vortex',store=vx.store.HTTPStore(base,client_options={"allow_http":True}))
            assert len(q)==all_rows
            with lock:open_calls=len(traces[tag])
            ids=[i*w//k for i in range(k)] if k else []
            if k:
                got=q.to_arrow(projection=[names[i] for i in ids]).read_all()
                expected=pa.Table.from_arrays([arrays[i] for i in ids],[names[i] for i in ids])
                assert got.equals(expected),(w,k)
            with lock:events=list(traces[tag])
            rs=[(a,b) for method,a,b in events if method=='GET']
            print(json.dumps(dict(width=w,projection=k,open_calls=open_calls,
               requests=len(events),body=sum(b-a for a,b in rs),unique=union(rs),
               object=len(bodies[str(w)]),sha256=sha256(bodies[str(w)]).hexdigest(),
               ranges=rs)),flush=True)
finally:
    server.shutdown();server.server_close();t.join()
