# entropy.py FILE [stride]: order-0 entropy (bits/byte) of the high and low byte planes of 16-bit tensors, and of the
# exponent field alone, vs DEFLATE-6 of each plane: how far byte-plane DEFLATE is from a per-plane entropy coder.
import sys, json, struct, zlib
import numpy as np
f = open(sys.argv[1], 'rb'); n = struct.unpack('<Q', f.read(8))[0]; h = json.loads(f.read(n)); h.pop('__metadata__', None)
stride = int(sys.argv[2]) if len(sys.argv) > 2 else 1
H = lambda a: float(-(lambda p: (p[p > 0] * np.log2(p[p > 0])).sum())(np.bincount(a, minlength=256) / len(a)))
tot = {'elems': 0, 'hi_H': 0.0, 'lo_H': 0.0, 'hi_D': 0, 'lo_D': 0, 'hi_H1': 0.0}
for i, (k, t) in enumerate(sorted(h.items(), key=lambda kv: kv[1]['data_offsets'][0])):
    if i % stride or t['dtype'] not in ('F16', 'BF16'): continue
    a, b = t['data_offsets']; f.seek(8 + n + a); u = np.frombuffer(f.read(b - a), '<u2')
    if len(u) < 4096: continue
    hi = (u >> 8).astype(np.uint8); lo = (u & 0xff).astype(np.uint8)
    tot['elems'] += len(u); tot['hi_H'] += H(hi) * len(u) / 8; tot['lo_H'] += H(lo) * len(u) / 8
    # order-1 (previous high byte as context) entropy of the high plane
    ctx = np.concatenate([[0], hi[:-1]]).astype(np.int64) * 256 + hi
    c2 = np.bincount(ctx, minlength=65536).reshape(256, 256).astype(float); rows = c2.sum(1, keepdims=True)
    with np.errstate(divide='ignore', invalid='ignore'):
        p = np.where(c2 > 0, c2 / rows, 1)
    tot['hi_H1'] += float(-(c2 * np.log2(p)).sum()) / 8
    tot['hi_D'] += len(zlib.compress(hi.tobytes(), 6)); tot['lo_D'] += len(zlib.compress(lo.tobytes(), 6))
print({k: round(v) for k, v in tot.items()})
