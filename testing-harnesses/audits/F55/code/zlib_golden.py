#!/usr/bin/env python3
"""Golden vectors for the engine's zlib emulation: deterministic inputs (the same generator as
zeros3_f55_test.go's f55GoldenInput), compressed by the system zlib exactly as QEMU compresses a QCOW2 cluster
(level 6, raw deflate with windowBits -12, memLevel 9, one call with Z_FINISH). Prints one line per vector:
name length sha256-of-output."""
import hashlib, sys, zlib

def gen(kind, n, seed):
    x = (seed * 0x9E3779B97F4A7C15 + 1) & (2**64 - 1)
    def nxt():
        nonlocal x
        x ^= (x << 13) & (2**64 - 1); x ^= x >> 7; x ^= (x << 17) & (2**64 - 1)
        return x
    words = [b"volume ", b"image ", b"cluster ", b"extent ", b"kernel ", b"package ", b"\x00\x00\x01", b"zeros3 "]
    out = bytearray()
    if kind == 'random':
        while len(out) < n: out += nxt().to_bytes(8, 'little')
    elif kind == 'text':
        while len(out) < n: out += words[nxt() % len(words)]
    elif kind == 'zeros':
        out = bytearray(n)
    elif kind == 'mixed':  # runs of text, random and repeats of earlier bytes near and far
        while len(out) < n:
            k = nxt() % 4; m = 16 + nxt() % 900
            if k == 0: out += bytes((nxt() & 0xff) for _ in range(m))
            elif k == 1 or len(out) < 300:
                for _ in range(m // 7): out += words[nxt() % len(words)]
            else:
                d = 1 + nxt() % min(len(out), 5000 if k == 2 else 300)
                for _ in range(m): out.append(out[-d])
    elif kind == 'binary':  # little-endian counters, as tables are
        i = seed
        while len(out) < n:
            out += (i * 4096).to_bytes(8, 'little'); i += 1 + nxt() % 3
    return bytes(out[:n])

VECTORS = [('random', 65536, 1), ('text', 65536, 2), ('zeros', 65536, 3), ('mixed', 65536, 4), ('mixed', 65536, 5),
           ('binary', 65536, 6), ('text', 4096, 7), ('mixed', 1000, 8), ('mixed', 200000, 9), ('text', 3, 10),
           ('mixed', 65536, 11), ('random', 70000, 12)]

for kind, n, seed in VECTORS:
    data = gen(kind, n, seed)
    c = zlib.compressobj(6, zlib.DEFLATED, -12, 9)
    out = c.compress(data) + c.flush()
    print(kind, n, seed, len(out), hashlib.sha256(out).hexdigest(), hashlib.sha256(data).hexdigest()[:16])
