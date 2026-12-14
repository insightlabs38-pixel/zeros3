#!/usr/bin/env python3
"""Price independent prefix blocks vs adjacent deltas using exact marker oracles."""
import bisect
import json
from pathlib import Path
import random
import struct
import sys

root = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
# Reuse precisely the LR883 attested release paths and synthetic session generator.
# Read just definitions; the older lab's top-level replay is not rerun.
code = compile((root / "lr883/roster.py").read_text().split("\nfor label,xs in load", 1)[0], "lr883/roster.py", "exec")
scope = {}
exec(code, scope)

def prefix(a, b):
    i = 0
    while i < min(len(a), len(b)) and a[i] == b[i]:
        i += 1
    return i

class Roster:
    def __init__(self, rows, width, mode):
        self.width, self.mode, self.n = width, mode, len(rows)
        self.ids = b"".join(u for _, u in rows)
        self.arena = bytearray()
        self.starts, self.tag_ends, self.offsets = [], [], []
        for i in range(0, len(rows), width):
            block = rows[i:i+width]
            self.starts.append(len(self.arena))
            base = block[0][0][:prefix(block[0][0], block[-1][0])] if mode == "block" else b""
            self.arena.extend(base)
            self.tag_ends.append(len(self.arena))
            prev = b""
            for k, _ in block:
                self.offsets.append(len(self.arena))
                if mode == "adjacent":
                    p = prefix(prev, k)
                    self.arena.extend(struct.pack("<HH", p, len(k)-p))
                    self.arena.extend(k[p:])
                else:
                    self.arena.extend(k[len(base):])
                prev = k
        self.offsets.append(len(self.arena))

    def fixed(self, i):
        j = i // self.width
        key = bytes(self.arena[self.starts[j]:self.tag_ends[j]]) + bytes(self.arena[self.offsets[i]:self.offsets[i+1] if i+1 == self.n or (i+1) % self.width else self.starts[j+1]])
        return key, self.ids[36*i:36*(i+1)]

    def walk(self, j):
        prev = b""
        for i in range(j*self.width, min(self.n, (j+1)*self.width)):
            a = self.offsets[i]
            p, n = struct.unpack_from("<HH", self.arena, a)
            prev = prev[:p]+bytes(self.arena[a+4:a+4+n])
            yield prev, self.ids[36*i:36*(i+1)]

    def seek(self, marker, n, anchors):
        if self.mode == "block":
            # Binary search exact compound rows. Return exactly the
            # requested window afterward; instrument comparisons separately.
            a, b, probes = 0, self.n, 0
            while a < b:
                m = (a+b)//2
                if self.fixed(m) <= marker:
                    a = m+1
                else:
                    b = m
                probes += 1
            return [self.fixed(i) for i in range(a, min(self.n, a+n))], probes
        j = max(0, bisect.bisect_right(anchors, marker)-1)
        out, skipped = [], 0
        for j in range(j, len(self.starts)):
            for pair in self.walk(j):
                if pair > marker:
                    out.append(pair)
                else:
                    skipped += 1
                if len(out) == n:
                    return out, skipped
        return out, skipped

def run(label, shape, rows):
    baseline = sum(16+20+36+len(k) for k,_ in rows)  # compact ISO, no charge changing
    rng = random.Random(346)
    queries = []
    for i in range(800):
        k,u=rows[rng.randrange(len(rows))]
        if i%4 == 0: u=b"~"
        if i%11 == 0: k+=b"/"
        if i%37 == 0: k=k[:len(k)//2]
        if i in (0,1): k,u=[(b"",b""),(b"\xff",b"")][i]
        n=(1,8,32,1000)[i%4]
        a=bisect.bisect_right(rows,(k,u))
        queries.append(((k,u),n,rows[a:a+n]))
    for width in (8,16,32):
        for mode in ("adjacent","block"):
            o=Roster(rows,width,mode)
            anchors=rows[::width] if mode=="adjacent" else None
            got=([o.fixed(i) for i in range(o.n)] if mode=="block" else
                [x for j in range(len(o.starts)) for x in o.walk(j)])
            assert got==rows, (label,shape,width,mode)
            ops=[]
            for marker,n,want in queries:
                out,work=o.seek(marker,n,anchors)
                assert out==want, (label,shape,width,mode,marker)
                ops.append(work)
            cost=len(o.arena)+len(o.ids)+len(rows)*20 # timestamp payload
            cost+=len(rows)*4                         # shared timestamp offset
            if anchors is None:
                cost+=8*len(o.starts)+4*len(o.offsets)
            else:
                cost+=sum(len(k)+36+12 for k,_ in anchors)
            assert cost>0
            print(json.dumps(dict(family=label,shape=shape,rows=len(rows),queries=len(queries),
                width=width,mode=mode,baseline=baseline,charged=cost,fits4MiB=cost<=4<<20,
                p95_seek_work=sorted(ops)[len(ops)*95//100-1]),sort_keys=True),flush=True)

for label, keys in scope["load"](root):
    for shape, count, hashed in (("original",1,False),("tenant11",11,False),("tenant16",16,False),("hash",4,True)):
        run(label,shape,scope["names"](keys,count,hashed))

from hashlib import sha256
import tarfile
path = root / "lr735/fixture/cmake-4.3.6.tar.gz"
assert sha256(path.read_bytes()).hexdigest() == "5f5ec0f2ca66b77bbf283279d2970b8dcf80d0423add634a9046f193aaf286ef"
with tarfile.open(path) as tar:
    holdout = sorted(x.name.split("/",1)[1].encode() for x in tar if x.isfile() and "/" in x.name)
for shape, hashed in [("original",False),("hash",True)]:
    run(path.name,shape,scope["names"](holdout,1,hashed))
