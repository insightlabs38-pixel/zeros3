#!/usr/bin/env python3
"""F47 dependency-aware placement model (LABELLED MODEL on real layouts and closures; no probabilities).

placement.py <store-out-dir> [label]
Input: the final inventory (packs with sizes and records; every live root with its closure). A root is lost
when any digest of its closure is held only by packs that are lost. Packs are protected per pack by MDS
RS(k,m) columns placed on n domains (the F47 candidate's domain mode; a pack is lost iff more than m of its
columns sit in failed domains). For every failure set of f domains (exhaustive, C(n,f)) the evaluator counts
roots lost, logical bytes lost, and packs lost. Policies at an equal or stated space budget:
  rot        per-pack rotation (the candidate): columns of pack p on domains (r_p + j) mod n
  copyset    packs confined to n/(k+m) disjoint domain groups, assigned round-robin by pack id
  closure    copysets, packs assigned so that packs sharing roots share a group (greedy by shared roots)
  fanin+1    rot, but the packs whose loss would cost the most roots (top share of bytes) get m+1
  racks      rot on domains grouped in racks of 2: failures are whole racks (correlated pairs)
  rackaware  as racks, but each pack's columns are placed so no rack holds more than one column
Also: repair ordering after a tolerated loss (endangered-first vs closure-weighted vs id order), as the
area under unprotected-roots over rebuilt bytes.
"""
import gzip, json, os, sys, itertools, random
from collections import defaultdict

d = sys.argv[1]
label = sys.argv[2] if len(sys.argv) > 2 else os.path.basename(d.rstrip('/'))
invd = os.path.join(d, 'inv')
fin = json.load(gzip.open(os.path.join(invd, sorted(f for f in os.listdir(invd) if f.endswith('.json.gz'))[-1])))
packs = [p for p in fin['packs'] if not p.get('remote')]
P = len(packs)
size = [p['size'] for p in packs]
holder = defaultdict(set)
for i, p in enumerate(packs):
    for r in p['recs']:
        holder[r[0]].add(i)
# a root depends on the packs that are the only holders of some digest it needs (other holders: loose files,
# manifest files, authority logs -- outside pack protection, treated as surviving here)
roots = []
for r in fin['roots']:
    need = set(r['c'] or []) | set(r.get('a') or []) | {r['m']}
    deps = []
    for x in need:
        hs = holder.get(x)
        if hs:
            deps.append(frozenset(hs))
    roots.append((r['n'], deps))
R = len(roots)
tot_bytes = sum(n for n, _ in roots)

def lost_roots(lost):
    nl, bl = 0, 0
    for n, deps in roots:
        if any(hs <= lost for hs in deps):
            nl += 1
            bl += n
    return nl, bl

# blast radius per pack (single loss), for fan-in weighting
blast = [lost_roots({i})[0] for i in range(P)]

def evaluate(name, n, cols_of, tol_of, fails, budget):
    """cols_of[i] = list of domains holding pack i's columns; tol_of[i] = m_i. fails = list of domain sets."""
    any_lost = sum_roots = max_roots = sum_bytes = packs_lost = 0
    for F in fails:
        F = set(F)
        lost = frozenset(i for i in range(P) if sum(1 for dd in cols_of[i] if dd in F) > tol_of[i])
        if lost:
            packs_lost += len(lost)
            nl, bl = lost_roots(lost)
            if nl:
                any_lost += 1
            sum_roots += nl
            max_roots = max(max_roots, nl)
            sum_bytes += bl
    F = len(fails)
    return {'policy': name, 'n': n, 'budget': round(budget, 4), 'fail_sets': F, 'sets_losing_roots': any_lost,
            'mean_roots_lost': round(sum_roots / F, 2), 'max_roots_lost': max_roots, 'mean_bytes_lost_share': round(sum_bytes / F / max(1, tot_bytes), 5),
            'mean_packs_lost': round(packs_lost / F, 3)}

def rot(n, k, m, i, pid):
    r = int(pid[:16], 16) % n
    return [(r + j) % n for j in range(k + m)]

out = []
def emit(row):
    row['label'] = label
    print(json.dumps(row), flush=True)

for (n, k, m) in [(6, 4, 2), (8, 4, 2), (12, 4, 2), (10, 6, 3)]:
    budget = sum(size) * m / k / sum(size)
    for f in (m + 1, m + 2):
        if f > n:
            continue
        fails = list(itertools.combinations(range(n), f))
        cols = [rot(n, k, m, i, p['id']) for i, p in enumerate(packs)]
        emit({**evaluate('rot', n, cols, [m] * P, fails, m / k), 'k': k, 'm': m, 'f': f})
        g = n // (k + m)
        if g >= 2:
            groups = [list(range(x * (k + m), (x + 1) * (k + m))) for x in range(g)]
            cs = [groups[i % g] for i in range(P)]
            emit({**evaluate('copyset', n, cs, [m] * P, fails, m / k), 'k': k, 'm': m, 'f': f})
            # closure: greedy, packs sharing the most roots go to the same group, groups balanced by bytes
            share = defaultdict(int)
            for _, deps in roots:
                ps = sorted({i for hs in deps for i in hs})
                for a, b in itertools.combinations(ps, 2):
                    share[(a, b)] += 1
            assign, load = {}, [0] * g
            for i in sorted(range(P), key=lambda i: -blast[i]):
                best, bs = None, None
                for x in range(g):
                    if load[x] > sum(size) / g * 1.25:
                        continue
                    sc = sum(share.get((min(i, j), max(i, j)), 0) for j, y in assign.items() if y == x)
                    key = (sc, -load[x])
                    if bs is None or key > bs:
                        best, bs = x, key
                if best is None:
                    best = min(range(g), key=lambda x: load[x])
                assign[i] = best
                load[best] += size[i]
            cl = [groups[assign[i]] for i in range(P)]
            emit({**evaluate('closure', n, cl, [m] * P, fails, m / k), 'k': k, 'm': m, 'f': f})
        # fan-in+1: top-blast packs holding <= 20% of bytes get m+1 (budget reported)
        order = sorted(range(P), key=lambda i: -blast[i] / max(1, size[i]))
        extra, acc = set(), 0
        for i in order:
            if acc + size[i] > 0.2 * sum(size):
                continue
            extra.add(i)
            acc += size[i]
        if k + m + 1 <= n:
            def plus(name, chosen, acc):
                cols2 = [rot(n, k, m + (1 if i in chosen else 0), i, p['id']) for i, p in enumerate(packs)]
                tol2 = [m + (1 if i in chosen else 0) for i in range(P)]
                b2 = (sum(size) * m / k + acc / k) / sum(size)
                emit({**evaluate(name, n, cols2, tol2, fails, b2), 'k': k, 'm': m, 'f': f, 'extra_bytes_share': round(acc / sum(size), 3)})
            plus('fanin+1', extra, acc)
            # equal-budget controls: the same byte share chosen at random (3 seeds) and by size
            for seed in (1, 2, 3):
                rr = random.Random(seed)
                order2 = list(range(P))
                rr.shuffle(order2)
                ch, a2 = set(), 0
                for i in order2:
                    if a2 + size[i] > acc:
                        continue
                    ch.add(i)
                    a2 += size[i]
                plus(f'random+1/{seed}', ch, a2)
            ch, a2 = set(), 0
            for i in sorted(range(P), key=lambda i: -size[i]):
                if a2 + size[i] > acc:
                    continue
                ch.add(i)
                a2 += size[i]
            plus('largest+1', ch, a2)
            # the engine-local proxy: records per byte (no closure scan), same byte share
            ch, a2 = set(), 0
            for i in sorted(range(P), key=lambda i: -len(packs[i]['recs']) / max(1, size[i])):
                if a2 + size[i] > acc:
                    continue
                ch.add(i)
                a2 += size[i]
            plus('density+1', ch, a2)
    # racks: domains 2r, 2r+1 share a rack; failure sets are whole racks
    if n % 2 == 0:
        racks = n // 2
        for fr in (1, 2):
            if fr > racks:
                continue
            fails = [sorted(x for r in rs for x in (2 * r, 2 * r + 1)) for rs in itertools.combinations(range(racks), fr)]
            cols = [rot(n, k, m, i, p['id']) for i, p in enumerate(packs)]
            emit({**evaluate('racks-rot', n, cols, [m] * P, fails, m / k), 'k': k, 'm': m, 'f_racks': fr})
            if k + m <= racks:
                # rack-aware: one column per rack (domain 2*rack + (pack parity bit))
                ra = []
                for i, p in enumerate(packs):
                    r0 = int(p['id'][:16], 16) % racks
                    ra.append([2 * ((r0 + j) % racks) + ((r0 + j) // racks + i) % 2 for j in range(k + m)])
                emit({**evaluate('racks-aware', n, ra, [m] * P, fails, m / k), 'k': k, 'm': m, 'f_racks': fr})
            else:
                # at most ceil((k+m)/racks) per rack: rot already alternates domains; report the tolerated racks
                per = -(-(k + m) // racks)
                emit({'policy': 'racks-aware', 'n': n, 'k': k, 'm': m, 'f_racks': fr, 'note': f'k+m={k+m} > racks={racks}: {per} columns per rack, tolerated racks {m // per}'})

# repair ordering after a tolerated loss of m domains under rot (n=8,k=4,m=2): rebuild packs at a constant rate;
# a root is "exposed" while any pack it needs has zero spare columns (one more failure would lose it).
n, k, m = 8, 4, 2
rnd = random.Random(47)
area = defaultdict(list)
for F in itertools.combinations(range(n), m):
    F = set(F)
    cols = [rot(n, k, m, i, p['id']) for i, p in enumerate(packs)]
    spare = [m - sum(1 for dd in cols[i] if dd in F) for i in range(P)]
    hit = [i for i in range(P) if spare[i] < m]
    if not hit:
        continue
    def exposed(done):
        z = {i for i in range(P) if spare[i] == 0 and i not in done}
        return sum(1 for _, deps in roots if any(hs & z and not (hs - z) for hs in deps))
    orders = {
        'id': sorted(hit, key=lambda i: packs[i]['id']),
        'endangered-first': sorted(hit, key=lambda i: (spare[i], packs[i]['id'])),
        'closure-weighted': sorted(hit, key=lambda i: (spare[i], -blast[i] / max(1, size[i]))),
        'largest-first': sorted(hit, key=lambda i: -size[i]),
        'record-density': sorted(hit, key=lambda i: (spare[i], -len(packs[i]['recs']) / max(1, size[i]))),
    }
    total = sum(size[i] for i in hit)
    for name, order in orders.items():
        done, a, pos = set(), 0.0, 0
        e = exposed(done)
        for i in order:
            a += e * size[i] / total
            done.add(i)
            e = exposed(done)
        area[name].append(a / max(1, R))
for name, v in area.items():
    emit({'exp': 'repair-order', 'policy': name, 'n': n, 'k': k, 'm': m, 'loss_sets': len(v),
          'mean_exposed_root_share_x_bytes': round(sum(v) / len(v), 5), 'max': round(max(v), 5)})
emit({'exp': 'summary', 'packs': P, 'roots': R, 'pack_bytes': sum(size), 'max_blast': max(blast) if blast else 0,
      'blast_top_share_bytes_20pct_roots': None})
