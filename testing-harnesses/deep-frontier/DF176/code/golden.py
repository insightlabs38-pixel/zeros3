#!/usr/bin/env python3
"""Golden vectors for imgZlib: what zlib (level 6, windowBits -12, memLevel 9, one call) makes of generated clusters.
The generator is written again in zeros3_df176_test.go (df176Cluster)."""
import hashlib, zlib
M = (1 << 64) - 1
def cluster(kind, n, seed):
    x = seed; out = bytearray()
    def r():
        nonlocal x
        x = (x * 6364136223846793005 + 1442695040888963407) & M
        return x >> 40
    words = [bytes(97 + r() % 26 for _ in range(2 + r() % 9)) for _ in range(300)]
    while len(out) < n:
        k = kind if kind < 6 else r() % 6
        run = n if kind < 6 else 200 + r() % 30000
        end = min(n, len(out) + run)
        while len(out) < end:
            if k == 0: out += words[r() % 300] + b" "
            elif k == 1: out.append(r() & 255)
            elif k == 2: out.append(r() & 3)
            elif k == 3: out += bytes(64)
            elif k == 4: out += bytes([r() & 1]) * (1 + r() % 700)
            else: out += (len(out) // 7 * 1103515245 & 0xffffffff).to_bytes(4, "little")
        del out[end:]
    return bytes(out)
if __name__ == "__main__":
    print("// zlib", zlib.ZLIB_RUNTIME_VERSION)
    for n in (1, 3, 512, 4096, 65536, 2 << 20):
        for kind in range(7):
            for seed in ((1,) if n > 65536 or n < 4096 else (1, 2, 3, 4, 5, 6) if kind == 6 else (1, 2)):
                p = cluster(kind, n, seed)
                z = zlib.compressobj(-1, zlib.DEFLATED, -12, 9); c = z.compress(p) + z.flush()
                print('\t{%d, %d, %d, %d, "%s"},' % (kind, n, seed, len(c), hashlib.sha256(c).hexdigest()[:16]))
