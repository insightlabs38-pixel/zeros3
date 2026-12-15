# probe.py OLD NEW [stride]: per-dtype exact residual statistics of NEW against OLD (same-named tensors, safetensors),
# DEFLATE-6 sizes of candidate exact transforms. Algorithm probe (bounded when stride>1), not a native measurement.
import sys, json, struct, zlib, collections
import numpy as np
def load(p):
    f = open(p, 'rb'); n = struct.unpack('<Q', f.read(8))[0]; h = json.loads(f.read(n)); h.pop('__metadata__', None)
    return f, 8 + n, h
def tensor(f, base, t):
    a, b = t['data_offsets']; f.seek(base + a); return f.read(b - a)
def planes(u8, w):
    return u8.reshape(-1, w).T.copy().tobytes() if w > 1 else u8.tobytes()
def chunked(fn, b, w, e=256 << 10):  # the engine's chunking: E=256Ki/w elements per plane chunk
    step = (e // w) * w; return b''.join(fn(b[i:i + step]) for i in range(0, len(b), step))
import lzma, os
D = (lambda b: len(lzma.compress(b, preset=6))) if os.environ.get('PROBE_XZ') else (lambda b: len(zlib.compress(b, 6)))
fo, bo, ho = load(sys.argv[1]); fn, bn, hn = load(sys.argv[2]); stride = int(sys.argv[3]) if len(sys.argv) > 3 else 1
W = {'F16': 2, 'BF16': 2, 'F32': 4}
acc = collections.defaultdict(lambda: collections.Counter())
for i, (name, t) in enumerate(sorted(hn.items(), key=lambda kv: kv[1]['data_offsets'][0])):
    if i % stride: continue
    nb = tensor(fn, bn, t); dt = t['dtype']; w = W.get(dt, 1); a = acc[dt]
    a['tensors'] += 1; a['bytes'] += len(nb)
    a['raw'] += D(nb)
    u = np.frombuffer(nb, np.uint8)
    a['planes'] += sum(D(planes(np.frombuffer(c, np.uint8), w)) for c in [nb[j:j + (256 << 10)] for j in range(0, len(nb), 256 << 10)])
    o = ho.get(name)
    if o is None or o['dtype'] != dt or o['shape'] != t['shape']:
        a['nobase_bytes'] += len(nb); continue
    ob = tensor(fo, bo, o)
    if ob == nb: a['identical_bytes'] += len(nb)
    x = (np.frombuffer(nb, np.uint8) ^ np.frombuffer(ob, np.uint8))
    a['xor_zero_bytes'] += int((x == 0).sum())
    xb = x.tobytes()
    a['xor_raw'] += D(xb)
    a['xor_planes'] += sum(D(planes(np.frombuffer(xb[j:j + (256 << 10)], np.uint8), w)) for j in range(0, len(xb), 256 << 10))
    if w == 2:
        n16 = np.frombuffer(nb, '<u2'); o16 = np.frombuffer(ob, '<u2'); x16 = n16 ^ o16
        a['elems'] += len(n16); a['elem_equal'] += int((x16 == 0).sum())
        # high-byte (sign/exponent) changed
        a['hi_changed'] += int(((x16 >> 8) != 0).sum())
        # integer difference of bit patterns (mod 2^16), zigzag
        d = (n16 - o16).view(np.int16).astype(np.int32)  # wrapping difference mod 2^16: exact, invertible
        z16 = ((d << 1) ^ (d >> 31)).astype('<u2')  # zigzag of the signed 16-bit difference
        a['sub_planes'] += sum(D(planes(np.frombuffer(z16.tobytes()[j:j + (256 << 10)], np.uint8), 2)) for j in range(0, len(z16) * 2, 256 << 10))
        # bit-plane transposition of the XOR (16 planes)
        bits = np.unpackbits(x16.view(np.uint8).reshape(-1, 2)[:, ::-1], axis=1)  # MSB first per element
        a['xor_bitplanes'] += D(np.packbits(bits.T, axis=1).tobytes())
        if dt == 'BF16':  # exact field split: exponent byte | sign+mantissa byte (rotate left by 1)
            r = ((x16 << 1) | (x16 >> 15)).astype('<u2')
            a['xor_rot_planes'] += sum(D(planes(np.frombuffer(r.tobytes()[j:j + (256 << 10)], np.uint8), 2)) for j in range(0, len(r) * 2, 256 << 10))
for dt, a in acc.items():
    print(dt, dict(a))
