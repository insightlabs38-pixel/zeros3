"""Linux proof of a bounded read-at view over immutable archives and trailer."""
import bisect
import hashlib
import os
from pathlib import Path
import sys

class Extents:
    def __init__(self, paths, trailer):
        self.handles = [os.open(p, os.O_RDONLY) for p in paths]
        self.sizes = [os.fstat(fd).st_size for fd in self.handles] + [len(trailer)]
        self.ends = []
        for n in self.sizes:
            self.ends.append((self.ends[-1] if self.ends else 0) + n)
        self.trailer = trailer
        self.read = 0

    def fill(self, target, off):
        if off < 0 or off + len(target) > self.ends[-1]:
            raise ValueError("outside validated extent view")
        while len(target):
            i = bisect.bisect_right(self.ends, off)
            start = self.ends[i] - self.sizes[i]
            n = min(self.ends[i] - off, len(target))
            if i == len(self.handles):
                target[:n] = self.trailer[off-start:off-start+n]
                z = n
            else:
                z = os.preadv(self.handles[i], [target[:n]], off-start)
            if z <= 0:
                raise EOFError("immutable extent unexpectedly ended")
            off += z
            target = target[z:]
            self.read += z

    def close(self):
        for fd in self.handles:
            os.close(fd)

def walk_parts(view, chunk, begin=0, last=None):
    packet = bytearray(64 << 10)
    v = memoryview(packet)
    total = hashlib.sha256()
    if last is None:
        last = view.ends[-1]
    offsets = []
    for start in range(begin, last, chunk):
        stop = min(start + chunk, last)
        part = hashlib.sha256()
        for off in range(start, stop, len(v)):
            x=v[:min(stop-off,len(v))]
            view.fill(x,off)
            total.update(x)
            part.update(x)
        offsets.append((start,stop,part.hexdigest()))
    return total.hexdigest(), offsets, len(packet)

def chunks(paths, trailer):
    for path in paths:
        with open(path,"rb") as origin:
            while data := origin.read(1<<20):
                yield data
    yield trailer

if __name__=="__main__":
    paths=[Path(s) for s in sys.argv[1:]] * 3
    trailer=b"LR451 loopback composite trailer";view=Extents(paths,trailer)
    stock=b"".join(chunks(paths,trailer))
    expect=hashlib.sha256(stock).hexdigest()
    assert len(stock)==view.ends[-1]
    try:
        for chunk in (1<<20,4<<20,16<<20):
            view.read=0
            total,ranges,bound=walk_parts(view,chunk)
            assert total==expect and view.read==len(stock)
            for start,stop,h in ranges:
                assert hashlib.sha256(stock[start:stop]).hexdigest()==h
            first,stop,h=ranges[len(ranges)//2]
            before=view.read
            h2,_,bound2=walk_parts(view,stop-first,first,stop)
            assert h==h2 and bound2==bound and view.read-before==stop-first
            print(f"bytes={len(stock)} partition={chunk} parts={len(ranges)} tail={ranges[-1][1]-ranges[-1][0]} identity_and_parts_read={before} reusable_payload_scratch={bound} exact_retry_read={view.read-before} sha256={total}")
    finally:
        view.close()
