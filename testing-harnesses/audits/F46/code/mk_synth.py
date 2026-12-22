#!/usr/bin/env python3
"""Synthetic (labelled as such) volume traces. Patterns:
  rand4k   : each generation writes W random 4 KiB blocks (half compressible text-like, half random)
  seq      : each generation writes one sequential run of R bytes continuing where the last ended
  entropy  : rand4k with only random (incompressible) content
  sparse   : a huge sparse volume; each generation writes W 4 KiB blocks at scattered offsets (metadata scaling)
usage: mk_synth.py OUTDIR PATTERN VOL_MIB GENS W_OR_R SEED
"""
import hashlib, json, os, random, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from mk_ext4_history import write_trace  # noqa: E402

BLK = 4096
WORDS = [w.encode() for w in 'the volume block page root generation snapshot clone sparse zero write read commit flush'.split()]


def content(rng, n, kind):
    if kind == 'random':
        return bytearray(rng.randbytes(n))
    out = bytearray()
    while len(out) < n:
        out += rng.choice(WORDS) + b' ' + str(rng.randrange(10 ** 6)).encode() + b'\n'
    return out[:n]


def main():
    out, pat, vol_mib, gens, w, seed = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]), int(sys.argv[5]), int(sys.argv[6])
    rng = random.Random(seed)
    size = vol_mib << 20
    os.makedirs(out, exist_ok=True)
    raw = os.path.join(out, 'base.raw')
    with open(raw, 'wb') as f:
        f.truncate(size)
    # Sparse images: track only written blocks; the digest is computed over the logical image.
    blocks = {}

    def digest():
        h = hashlib.sha256()
        zero = bytes(1 << 20)
        pos = 0
        for off in sorted(blocks):
            while pos + len(zero) <= off:
                h.update(zero)
                pos += len(zero)
            if off > pos:
                h.update(bytes(off - pos))
            h.update(blocks[off])
            pos = off + BLK
        while pos < size:
            n = min(len(zero), size - pos)
            h.update(zero[:n])
            pos += n
        return h.hexdigest()

    meta = dict(kind='synthetic-' + pat, size=size, block=BLK, gens=[dict(gen=0, sha256=digest(), trace=None)])
    cursor = 0
    for g in range(1, gens + 1):
        runs = []
        if pat in ('rand4k', 'entropy', 'sparse'):
            offs = sorted(set(rng.randrange(size // BLK) * BLK for _ in range(w)))
            for o in offs:
                kind = 'random' if pat == 'entropy' or rng.random() < 0.5 else 'text'
                runs.append([o, content(rng, BLK, kind)])
        elif pat == 'seq':
            n = w
            if cursor + n > size:
                cursor = 0
            data = content(rng, n, 'text')
            runs.append([cursor, data])
            cursor += n
        merged = []
        for o, d in runs:
            if merged and merged[-1][0] + len(merged[-1][1]) == o:
                merged[-1][1] += d
            else:
                merged.append([o, bytearray(d)])
        for o, d in merged:
            for k in range(0, len(d), BLK):
                blocks[o + k] = bytes(d[k:k + BLK])
        tp = os.path.join(out, f'g{g:04d}.trace')
        write_trace(tp, merged)
        meta['gens'].append(dict(gen=g, sha256=digest(), runs=len(merged), bytes=sum(len(d) for _, d in merged), trace=os.path.basename(tp)))
    with open(os.path.join(out, 'meta.json'), 'w') as f:
        json.dump(meta, f, indent=1)
    print(out, len(meta['gens']))


if __name__ == '__main__':
    main()
