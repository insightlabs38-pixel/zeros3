"""F50 placement oracle and planner (research harness).

Input: chunk sets from zz_f50chunks_test.go (one JSON line per bucket/key, every retained version's chunks).
Exact: unique chunk bytes stored by each partition under a layout, against one store holding everything; the
difference is cross-partition duplicate material (before compression; the allocated-byte runs measure after).
Layouts: bucket hash (FNV-64a, as the lab router), key hash, and content-affine maps planned either from exact
chunk sets or from small per-bucket sketches (bottom-k over chunk digests, what an owner could publish), under a
balance bound on each partition's bytes. Prints one JSON line per (layout, partitions).
usage: placement.py CHUNKS.jsonl P [P ...] [--k 256] [--slack 0.3]"""
import json, sys, argparse, itertools

ap = argparse.ArgumentParser()
ap.add_argument('chunks')
ap.add_argument('parts', type=int, nargs='+')
ap.add_argument('--k', type=int, default=256)
ap.add_argument('--slack', type=float, default=0.3)
ap.add_argument('--label', default='')
ap.add_argument('--emit-map', type=int, default=0, help='print the affine-sketch bucket map for this many partitions and exit')
a = ap.parse_args()

def fnv64a(b):
    h = 0xcbf29ce484222325
    for c in b:
        h ^= c
        h = (h * 0x100000001b3) & 0xffffffffffffffff
    return h

rows = [json.loads(l) for l in open(a.chunks)]
size = {}          # chunk -> length
bset = {}          # bucket -> set of chunks
kset = []          # (bucket, key, set)
for r in rows:
    s = set()
    for d, n in r['c'] or []:
        size[d] = n
        s.add(d)
    bset.setdefault(r['b'], set()).update(s)
    kset.append((r['b'], r['k'], s))
buckets = sorted(bset)
def ubytes(s):
    return sum(size[c] for c in s)
U = ubytes(set(size))
bbytes = {b: ubytes(bset[b]) for b in buckets}

def score(assign_sets, P, name):
    per = [ubytes(s) for s in assign_sets]
    tot = sum(per)
    avg = tot / P
    print(json.dumps({'label': a.label, 'layout': name, 'parts': P, 'unique_all': U, 'unique_sum': tot,
                      'dup_bytes': tot - U, 'dup_frac': round((tot - U) / U, 4), 'per_part': per,
                      'balance_max_over_avg': round(max(per) / avg, 3) if avg else 0}))

def by_bucket(mapping, P):
    sets = [set() for _ in range(P)]
    for b in buckets:
        sets[mapping[b]] |= bset[b]
    return sets

# sketches: bottom-k of a 64-bit prefix of each digest, with the chunk length kept for byte estimates
def sketch(s):
    hs = sorted((int(c[:16], 16), size[c]) for c in s)
    return hs[:a.k]
SK = {b: sketch(bset[b]) for b in buckets}

def est_shared(b1, b2):
    """bytes shared by two buckets, estimated from their sketches only"""
    s1, s2 = dict(SK[b1]), dict(SK[b2])
    union = sorted(set(s1) | set(s2))[:a.k]
    if not union:
        return 0.0
    both = [h for h in union if h in s1 and h in s2]
    if len(union) < a.k:   # whole sets fit in the sketch: exact
        return float(sum(s1[h] for h in both))
    span = union[-1] / 2.0**64          # fraction of hash space the k smallest cover
    n_union = len(union) / span
    frac = len(both) / len(union)
    mean = (sum(s1[h] for h in both) / len(both)) if both else 0
    return frac * n_union * mean

def exact_shared(b1, b2):
    return float(ubytes(bset[b1] & bset[b2]))

def plan(P, shared):
    """greedy affine placement: largest bucket first, to the partition it shares most bytes with,
    within (1+slack) of the average partition load (estimated by bucket bytes)"""
    cap = (1 + a.slack) * sum(bbytes.values()) / P
    load = [0.0] * P
    members = [[] for _ in range(P)]
    out = {}
    for b in sorted(buckets, key=lambda x: -bbytes[x]):
        best, bestv = None, None
        for p in range(P):
            gain = sum(shared(b, m) for m in members[p])
            fits = load[p] + bbytes[b] - gain <= cap or not members[p]
            v = (fits, gain, -load[p])
            if bestv is None or v > bestv:
                best, bestv = p, v
        out[b] = best
        members[best].append(b)
        load[best] += bbytes[b] - bestv[1]
    return out

if a.emit_map:
    m = plan(a.emit_map, est_shared)
    print(','.join('%s=%d' % (b, m[b]) for b in buckets))
    sys.exit(0)
for P in a.parts:
    score(by_bucket({b: fnv64a(b.encode()) % P for b in buckets}, P), P, 'bucket-hash')
    ks = [set() for _ in range(P)]
    for b, k, s in kset:
        ks[fnv64a(b.encode() + b'\x00' + k.encode()) % P] |= s
    score(ks, P, 'key-hash')
    score(by_bucket(plan(P, exact_shared), P), P, 'affine-exact')
    score(by_bucket(plan(P, est_shared), P), P, 'affine-sketch%d' % a.k)
    if len(buckets) <= 9 and P <= 4:  # exhaustive best bucket map (no balance bound), for reference
        best = None
        for combo in itertools.product(range(P), repeat=len(buckets)):
            if len(set(combo)) < min(P, len(buckets)):
                continue
            t = sum(ubytes(x) for x in by_bucket(dict(zip(buckets, combo)), P))
            if best is None or t < best[0]:
                best = (t, combo)
        score(by_bucket(dict(zip(buckets, best[1])), P), P, 'best-map-unbounded')
