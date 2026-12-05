"""Compare optional admission with explicit full-fill cost (standard library only).

This simulator is intentionally a single eviction pool, no concurrent requests
or ghost expiry. It is not a reconstruction of the engine's sharded SLRU.
"""
import argparse
import collections
import functools
import json
import random
import statistics


def optimal(q, cap):
    # A state record contains resident keys. Static per-key size. No prefetch.
    sizes = {k: s for k, d, f, h, s in q}
    bymask = {k: 1 << j for j, k in enumerate(sizes)}
    weights = {bymask[k]: s for k, s in sizes.items()}

    @functools.cache
    def weight(mask):
        if mask == 0:
            return 0
        bit = mask & -mask
        return weights[bit] + weight(mask ^ bit)

    @functools.cache
    def walk(i, mask):
        if i == len(q):
            return 0
        k, direct, fill, hit, size = q[i]
        bit = bymask[k]
        if mask & bit:
            return min(hit, direct) + walk(i+1, mask)
        best = direct + walk(i+1, mask)
        if size <= cap:
            if size + weight(mask) <= cap:
                return min(best, fill + walk(i+1, mask | bit))
            keep = mask
            while True:
                if size + weight(keep) <= cap:
                    best = min(best, fill + walk(i+1, keep | bit))
                if keep == 0:
                    break
                keep = (keep - 1) & mask
        return best
    return walk(0, 0)


def online(q, cap, mode):
    cache = collections.OrderedDict()
    debt, seen = collections.Counter(), collections.Counter()
    used = total = evictions = fills = hits = 0
    for k, d, f, h, s in q:
        if k in cache:
            hits += 1
            total += h
            cache.move_to_end(k)
            continue
        seen[k] += 1
        should = False
        if mode in ('two', 'four'):
            should = seen[k] >= {'two': 2, 'four': 4}[mode]
        if mode == 'debt':
            # Accumulated direct-vs-hit savings are backward-looking evidence.
            # Only the premium F-D is due now. Require two observations even
            # for cheap fills. Bound debt so stale evidence cannot grow forever.
            should = seen[k] > 1 and debt[k] >= max(0, f-d)
            debt[k] = min(max(f, d), debt[k] + max(0, d-h))
        if not should or s > cap:
            total += d
            continue
        while used+s > cap:
            old, size = cache.popitem(last=False)
            used -= size
            evictions += 1
            if mode == 'debt':
                debt.pop(old, None)
                seen.pop(old, None)
        total += f
        fills += 1
        cache[k] = s
        used += s
    return [total, fills, hits, evictions]


def self_test():
    def brute(q, cap, state=frozenset()):
        if not q:
            return 0
        (k, d, f, h, w), *tail = q
        if k in state:
            return min(h, d) + brute(tail, cap, state)
        out = d + brute(tail, cap, state)
        for mask in range(1 << len(state)):
            rem = frozenset(v for i, v in enumerate(state) if mask >> i & 1) | {k}
            if sum(v+1 for v in rem) <= cap:
                out = min(out, f + brute(tail, cap, rem))
        return out

    r = random.Random(40623)
    for _ in range(300):
        q = []
        for _ in range(r.randint(1, 9)):
            k, d = r.randrange(3), r.randrange(1, 20)
            q.append((k, d, d+r.randrange(20), r.randrange(d+1), k+1))
        cap = r.randrange(7)
        best = optimal(q, cap)
        assert best == brute(q, cap)
        for mode in ('two', 'four', 'debt'):
            assert online(q, cap, mode)[0] >= best
    assert optimal([(0, 100, 100, 0, 1)]*4, 1) == 100
    assert optimal([(0, 1, 128, 0, 1)]*4, 1) == 4
    print(json.dumps({'type':'check','independent_bruteforce':300}))


def leads(shape):
    if shape == 'two-pass':
        return [(k, 128, 0) for k in range(6)]*2
    if shape == 'hot':
        return [(k, 1024, 0) for k in range(3)]*18
    if shape == 'phase':
        return [(k, 1024, 8192) for k in range(3)]*9 + [(k, 1024, 0) for k in range(3, 6)]*9
    if shape == 'mix':
        return [(k, n, p) for a in range(18)
                 for k, n, p in [(a % 4 + 2, 128, 0)]*2 + [(0, 1024, 8192), (1, 4096, 0)]]
    return [(k, 8192, 0) for k in range(6) for _ in range(4)]


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('logs', nargs='*')
    a = p.parse_args()
    self_test()
    m = collections.defaultdict(list)
    for path in a.logs:
        with open(path) as fp:
            for l in fp:
                if '{"' not in l:
                    continue
                row = json.loads(l[l.index('{"'):])
                if row['type'] == 'cost':
                    m[row['kind'], row['n'], row['rel']].append(row)
    for kind in sorted(set(k for k, _, _ in m)):
        for shape in ('two-pass','hot','phase','mix','wide'):
            for cap in (2, 4, 6):
                for metric in ('B','ns'):
                    q = []
                    for key, n, rel in leads(shape):
                        rows = m[kind, n, rel]
                        d = statistics.median(x['direct_'+metric] for x in rows)
                        f = statistics.median(x['fill_'+metric] for x in rows)
                        h = 0 if metric == 'B' else statistics.median(x['hit_ns'] for x in rows)
                        q.append((key, d, f, h, 1))
                    out = {mode: online(q, cap, mode) for mode in ('two','four','debt')}
                    out.update(kind=kind, shape=shape, metric=metric, cap=cap, bypass=sum(e[1] for e in q), optimum=optimal(q,cap))
                    print(json.dumps(out,sort_keys=True))


if __name__ == '__main__':
    main()
