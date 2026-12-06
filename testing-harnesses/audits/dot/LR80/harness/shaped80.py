#!/usr/bin/env python3
"""Actual HTTP Range requests to an in-process loopback test server.
Per-request delay and dedicated-stream bandwidth are artificial. No cloud
service, shared link, cache, production credentials or package is used.
"""
from concurrent.futures import ThreadPoolExecutor
from hashlib import sha256
from http.client import HTTPConnection
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from statistics import median
from threading import Thread, Lock
from time import monotonic, sleep
import random, re, sys
from frontier80 import PAGE, norm, oracle, stock

class Sim:
    def __init__(self, data, delay, speed):
        self.data = data
        self.delay = delay
        self.speed = speed
        self.calls = self.bytecount = 0
        self.mu = Lock()
        sim = self
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass
            def do_GET(self):
                m=re.fullmatch(r"bytes=(\d+)-(\d+)", self.headers.get("Range",""))
                if self.path!="/pack" or m is None:
                    self.send_error(400);return
                lo,hi=map(int,m.groups());hi+=1
                if lo>=hi or hi>len(sim.data):
                    self.send_error(416);return
                sleep(sim.delay+(hi-lo)/sim.speed)
                with sim.mu:sim.calls+=1;sim.bytecount+=hi-lo
                self.send_response(206)
                self.send_header("Content-Range",f"bytes {lo}-{hi-1}/{len(sim.data)}")
                self.send_header("Content-Length",str(hi-lo))
                self.end_headers()
                self.wfile.write(memoryview(sim.data)[lo:hi])
        self.server=ThreadingHTTPServer(("127.0.0.1",0),Handler)
        self.server.request_queue_size=64
        self.thread=Thread(target=self.server.serve_forever,daemon=True)
        self.thread.start()
    def request(self, span):
        lo,hi=(span[0]*PAGE, min(len(self.data),span[1]*PAGE))
        conn=HTTPConnection("127.0.0.1",self.server.server_address[1],timeout=5)
        try:
            conn.request("GET","/pack",headers={"Range":f"bytes={lo}-{hi-1}"})
            response=conn.getresponse()
            assert response.status==206
            assert response.getheader("Content-Range")==f"bytes {lo}-{hi-1}/{len(self.data)}"
            buf=response.read()
            assert len(buf)==hi-lo
            return lo,hi,buf
        finally:conn.close()
    def run(self,demand,plan,concurrency):
        a,b=self.calls,self.bytecount
        t=monotonic()
        with ThreadPoolExecutor(max_workers=concurrency) as ex:
            rs=list(ex.map(self.request,plan))
        t=monotonic()-t
        for l,h in demand:
            parts=[]; pos=l
            for a0,b0,buf in rs:
                end=min(b0,h)
                if a0<=pos<end:
                    parts.append(buf[pos-a0:end-a0]);pos=end
                if pos==h:break
            assert pos==h,(l,h,plan)
            assert sha256(b"".join(parts)).digest()==sha256(self.data[l:h]).digest()
        assert len(rs)==self.calls-a
        assert sum(h-l for l,h,_ in rs)==self.bytecount-b
        return self.calls-a,self.bytecount-b,t*1000
    def close(self):
        self.server.shutdown();self.server.server_close();self.thread.join()

def main(paths):
    raw=b"".join(Path(f).read_bytes()[:8<<20] for f in paths)
    print("PAYLOAD80",len(raw),sha256(raw).hexdigest(),sep="\t")
    assert len(raw)>5<<20
    rng=random.Random(43229)
    print("timing\tshape\tparallel\trep\tpolicy\tcalls\tbytes\tlogical_checks\tms")
    for timing,delay,speed in (("near",.0015,90_000_000),("delayed",.016,28_000_000)):
        sim=Sim(raw,delay,speed)
        try:
            for shape,choice in (("clustered",(1,1,2,3,3)),("strided",(6,9,12,18,27))):
                for P in (1,4,8):
                    for rep in range(6):
                        pos=rng.randint(2,36)*PAGE
                        demands=[]
                        for _ in range(10):
                            l=pos+rng.choice(choice)*PAGE+rng.randint(256,4096)
                            pos=l+rng.randint(4096,20480)
                            demands.append((l,pos))
                        a=norm(demands,len(raw))
                        useful=sum(h-l for l,h in a)
                        cap=64 # fixed 1 MiB for all allowed physical GETs
                        cost=max(1,round(delay*speed/PAGE))
                        policies={"fixed":stock(demands,len(raw),256<<10,cap),
                                  "zero":stock(demands,len(raw),0,cap),
                                  "frontier":oracle(a,cap,cost,P,useful//8)}
                        order=list(policies);rng.shuffle(order)
                        for l in order:
                            n,b,ms=sim.run(demands,policies[l],P)
                            print(timing,shape,P,rep,l,n,b,len(demands),round(ms,4),sep="\t",flush=True)
        finally:sim.close()
if __name__=="__main__":main(sys.argv[1:])
