#!/usr/bin/env python3
"""Price physical sparse conservation for an immutable copied file range."""
import errno
import hashlib
import json
import os
import random
import tempfile
from pathlib import Path

MiB = 1 << 20
CHUNK = 64 << 10

def pwrite_all(fd, data, at):
    data = memoryview(data)
    while data:
        count = os.pwrite(fd, data, at)
        if count <= 0:
            raise OSError("short output write")
        data = data[count:]
        at += count

def digest(fd, begin, length):
    h = hashlib.sha256()
    off = begin
    while off < begin + length:
        b = os.pread(fd, min(CHUNK, begin + length - off), off)
        if not b:
            raise EOFError("fixture shortened")
        h.update(b)
        off += len(b)
    return h.hexdigest()

def copy_range(src, dst, begin, length, sparse):
    off, end, bytes_written, extents = begin, begin + length, 0, 0
    while off < end:
        first, last = off, end
        if sparse:
            try:
                first = os.lseek(src, off, os.SEEK_DATA)
            except OSError as e:
                if e.errno == errno.ENXIO:
                    break
                if e.errno not in (errno.EINVAL, errno.ENOTSUP):
                    raise
                sparse = False
                first = off
            if sparse and first < end:
                try:
                    last = min(end, os.lseek(src, first, os.SEEK_HOLE))
                except OSError as e:
                    if e.errno not in (errno.EINVAL, errno.ENOTSUP):
                        raise
                    sparse = False
                    first, last = off, end
        if first >= end:
            break
        if first < off or last <= first:
            raise OSError("invalid filesystem extent")
        pos = first
        extents += 1
        while pos < last:
            buff = os.pread(src, min(CHUNK, last - pos), pos)
            if not buff:
                raise EOFError("fixture shortened during copy")
            pwrite_all(dst, buff, pos - begin)
            pos += len(buff)
            bytes_written += len(buff)
        off = last
    os.ftruncate(dst, length)
    os.fsync(dst)
    return bytes_written, extents

def run():
    for kind in ("dense", "mixed", "sparse"):
        with tempfile.TemporaryDirectory(prefix="ext4-proof-",dir=Path(__file__).parent) as d:
            path = Path(d, "src")
            with path.open("w+b", buffering=0) as f:
                fd = f.fileno()
                size = 16 * MiB + 4096
                os.ftruncate(fd, size)
                rng = random.Random(922)
                pwrite_all(fd,rng.randbytes(8192),0)
                if kind == "dense":
                    positions = range(8192, size, CHUNK)
                elif kind == "mixed":
                    positions = range(3*MiB, 5*MiB, CHUNK)
                else:
                    positions = []
                for off in positions:
                    pwrite_all(fd, rng.randbytes(min(CHUNK, size-off)), off)
                for off in (6 * MiB + 213, 13 * MiB + 1181):
                    pwrite_all(fd,rng.randbytes(4096),off)
                os.fsync(fd)
                for first in (4096, 4127):
                    for limit in (8 * MiB, 16 * MiB):
                        n = min(limit, size-first)
                        want = digest(fd, first, n)
                        results = {}
                        for mode in (False,True):
                            out = Path(d, f"out-{mode}")
                            with out.open("w+b", buffering=0) as dst:
                                written, extents = copy_range(fd,dst.fileno(),first,n,mode)
                                st = os.fstat(dst.fileno())
                                if st.st_size != n or digest(dst.fileno(),0,n) != want:
                                    raise AssertionError("range bytes or length differ")
                                results["sparse" if mode else "dense"] = {
                                    "allocated":st.st_blocks*512,"written":written,"extents":extents,
                                }
                        print(json.dumps(dict(kind=kind, first=first, length=n, sha256=want, **results),sort_keys=True))
if __name__ == "__main__":
    run()
