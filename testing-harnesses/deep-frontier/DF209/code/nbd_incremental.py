#!/usr/bin/python3.12
"""An incremental backup program that knows NBD and nothing of ZeroS3 (libnbd): brings FILE from an older state to the export's by its
dirty bitmap.   nbd_incremental.py SOCKET EXPORT CONTEXT FILE"""
import nbd, os, sys
sock, export, ctx, path = sys.argv[1:]
h = nbd.NBD(); h.set_export_name(export); h.add_meta_context(ctx); h.connect_unix(sock)
if not h.can_meta_context(ctx): sys.exit("the server has no such context")
size, off, dirty = h.get_size(), 0, []
def extent(name, at, entries, err):
    global off
    assert name == ctx and at == off
    for i in range(0, len(entries), 2):
        if entries[i + 1] & 1:
            if dirty and dirty[-1][0] + dirty[-1][1] == off: dirty[-1][1] += entries[i]
            else: dirty.append([off, entries[i]])
        off += entries[i]
while off < size: h.block_status(min(size - off, 1 << 30), off, extent)
f = os.open(path, os.O_RDWR); os.ftruncate(f, size); n = 0
for o, l in dirty:
    while l:
        k = min(l, 4 << 20); os.pwrite(f, h.pread(k, o), o); o, l, n = o + k, l - k, n + k
os.fsync(f); print(n)
