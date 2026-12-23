#!/usr/bin/env python3
"""How a mapped image's blocks may be cut into chunks, and what two images then share. usage: align.py IMAGE...
Unique MB after each image for: single 4 KiB blocks; fixed 64 KiB; extents cut by block content (DF148: 4 to 16 blocks,
cut after a block whose CRC is 0 mod 8); the same without content (16 blocks of each allocated run); content and after a
block that ends in a zero byte (tail); that with the zeros at the end left out of the chunk (trim). TREE=DIR: the files
of the last image, small ones being one object chunk each. zlib.crc32 stands
for the engine's CRC32C. Metadata is not counted: chunks are."""
import sys, zlib, hashlib
B = 4096; Z = bytes(B)
def runs(p):
    run = []
    with open(p, 'rb') as f:
        n = 0
        while True:
            b = f.read(B)
            if not b: break
            if b == Z[:len(b)]:
                if run: yield run
                run = []
            else: run.append((n, b))
            n += 1
    if run: yield run
def cut(kind, run):
    if kind == 'block':
        for _, b in run: yield b
        return
    cur = []
    for n, b in run:
        if kind == 'fixed64k' and cur and n % 16 == 0:
            yield b''.join(cur); cur = []
        cur.append(b)
        if kind == 'run16' and len(cur) == 16 or kind == 'content' and (len(cur) == 16 or len(cur) >= 4 and zlib.crc32(b) % 8 == 0):
            yield b''.join(cur); cur = []
        if kind in ('tail', 'trim') and (b[-1] == 0 or len(cur) == 16 or len(cur) >= 4 and zlib.crc32(b) % 8 == 0):
            c = b''.join(cur); cur = []
            yield c.rstrip(b'\0') if kind == 'trim' else c
    if cur: yield b''.join(cur)
import os
files = {}
if os.environ.get('TREE'):
    for dp, _, fns in os.walk(os.environ['TREE']):
        for f in fns:
            q = os.path.join(dp, f)
            if os.path.isfile(q) and not os.path.islink(q) and 0 < os.path.getsize(q) <= 16384: files[hashlib.sha1(open(q,'rb').read()).digest()] = os.path.getsize(q)
for kind in os.environ.get('KINDS', 'block fixed64k run16 content tail trim').split():
    seen, tot, out, deflated = {}, 0, [], 0
    for p in sys.argv[1:]:
        for r in runs(p):
            for c in cut(kind, r):
                h = hashlib.sha1(c).digest()
                if h not in seen:
                    seen[h] = 1; tot += len(c); deflated += min(len(c), len(zlib.compress(c, 1)))
        out.append(f'{tot/1e6:.1f}')
    print(f'{kind:9} raw MB after each image {" ".join(out)} | chunks {len(seen)} | deflate-1 per chunk {deflated/1e6:.1f}'
          + (f' | of {sum(files.values())/1e6:.1f} MB distinct files of up to 16 KiB, {sum(n for h, n in files.items() if h in seen)/1e6:.1f} MB are chunks' if files else ''))
