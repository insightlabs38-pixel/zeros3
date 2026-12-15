#!/usr/bin/env python3
"""DF101 lifetime-placement oracle (trace-driven; DF85 agA/agB schedule).

Trace: DF85 synth:zipf:<keys>:<versions> (Zipf 1.1 keys, a fresh 0.5-12.5 KiB body per version), loops of
putN:<p>; seal the loop's segment; compressing rewrite (the first carry, every arm pays it); passN:2 with
MaxLivePercent ml and MaxSourcePacks 8; prune:<keep> (keep the newest <keep> historical versions); clock.
A record dies when its version is pruned. Carries write survivors of the doomed packs in seal/physical
order into output packs of 64 MiB, split by the arm's class. Byte-hours integrate allocated pack bytes
(live and dead) over the clock. Placement classes:
  arrival  : one output stream (the incumbent)
  curhist  : current version vs history-only at carry time
  heat     : SepBIT-style: the key's previous version lived < median lifetime (in versions written) = hot
  curheat  : curhist x heat (4 classes)
  oracle   : true death loop (bucketed by 4 loops)
"""
import math, random, sys, statistics

def gen(keys, versions, seed=85):
    r = random.Random(seed)
    # Zipf(1.1) over [0, keys) by inverse CDF table
    w = [1.0 / (k + 1) ** 1.1 for k in range(keys)]
    tot = sum(w); cdf = []; a = 0
    for x in w:
        a += x / tot; cdf.append(a)
    perm = list(range(keys)); r.shuffle(perm)
    import bisect
    out = []
    for i in range(versions):
        k = perm[min(bisect.bisect_left(cdf, r.random()), keys - 1)]
        out.append((k, 512 + r.randrange(12 << 10)))
    return out

def run(trace, putn, keep, hours, ml, arm, ratio=0.5, target=64 << 20):
    loops = math.ceil(len(trace) / putn)
    # versions per key, in order: list of record ids
    vers = {}
    size = {}; death = {}; born = {}; key_of = {}
    prev_life = {}  # key -> lifetime (versions written) of its last overwritten version
    lives = []
    clock_v = 0
    # first pass: compute deaths (prune at the end of each loop)
    hist = {}
    for L in range(loops):
        for i in range(L * putn, min((L + 1) * putn, len(trace))):
            k, s = trace[i]
            rid = i
            size[rid] = int(s * ratio); born[rid] = i; key_of[rid] = k
            hist.setdefault(k, []).append(rid)
        for k, vs in hist.items():
            # current = vs[-1]; history = vs[:-1]; keep newest `keep` history versions
            if len(vs) - 1 > keep:
                for rid in vs[:len(vs) - 1 - keep]:
                    if rid not in death:
                        death[rid] = L
                hist[k] = vs[len(vs) - 1 - keep:]
    INF = 10 ** 9
    for rid in size:
        death.setdefault(rid, INF)
    # heat: lifetime (in versions written) of the previous version of the same key, observed when overwritten
    lastv = {}; heat_life = {}
    for i, (k, s) in enumerate(trace):
        if k in lastv:
            heat_life[i] = i - lastv[k]  # how long the previous version stayed current
        lastv[k] = i
    med = statistics.median(heat_life.values()) if heat_life else 1
    def cls(rid, L, current):
        if arm == 'arrival': return 0
        hot = rid in heat_life and heat_life[rid] < med
        if arm == 'curhist': return 0 if current(rid) else 1
        if arm == 'heat': return 1 if hot else 0
        if arm == 'curheat': return (0 if current(rid) else 2) + (1 if hot else 0)
        if arm == 'oracle': return min(death[rid] - L, 10 ** 6) // 4 if death[rid] < INF else 10 ** 7
    packs = []  # [seq, [rids]]
    seq = 0; written = 0; bh = 0.0; nfsync = 0
    curv = {}
    def alloc(p): return sum(size[r] for r in p[1]) + 68 * len(p[1]) + 4096
    def live_b(p, L): return sum(size[r] for r in p[1] if death[r] > L)
    for L in range(loops):
        lo, hi = L * putn, min((L + 1) * putn, len(trace))
        for i in range(lo, hi): curv[trace[i][0]] = i
        current = lambda rid: curv.get(key_of[rid]) == rid
        seg = list(range(lo, hi))
        # seal + compressing rewrite: the first carry (the incumbent writes one pack; arms split it)
        outs = {}
        for r in seg: outs.setdefault(cls(r, L, current), []).append(r)
        for c in sorted(outs):
            seq += 1; packs.append([seq, outs[c]]); written += alloc(packs[-1]); nfsync += 1
        # two passes: delete dead packs, rewrite <= ml% live (8 sources, lowest live share first)
        for _ in range(2):
            packs = [p for p in packs if live_b(p, L - 1) > 0]  # deaths of this loop happen at its prune
            cand = [(live_b(p, L - 1) / max(1, sum(size[r] for r in p[1])), p) for p in packs]
            sel = [p for u, p in sorted(cand, key=lambda x: x[0]) if u * 100 <= ml][:8]
            if not sel: continue
            sel.sort(key=lambda p: p[0])
            outs = {}
            for p in sel:
                for r in p[1]:
                    if death[r] > L - 1: outs.setdefault(cls(r, L, current), []).append(r)
            ids = set(id(p) for p in sel)
            packs = [p for p in packs if id(p) not in ids]
            for c in sorted(outs):
                rs = outs[c]
                while rs:
                    chunk, b = [], 0
                    while rs and b < target:
                        chunk.append(rs.pop(0)); b += size[chunk[-1]]
                    seq += 1; packs.append([seq, chunk]); written += alloc(packs[-1]); nfsync += 1
        # prune at the end of the loop, then the clock
        bh += sum(alloc(p) for p in packs) * hours
    dead_bh = 0
    return dict(arm=arm, ml=ml, byte_hours=bh, written=written, packs_end=len(packs),
                alloc_end=sum(alloc(p) for p in packs), fsync=nfsync)

if __name__ == '__main__':
    for name, keys, versions, putn, keep, hours in [('agA', 2000, 15000, 300, 2, 12), ('agB', 4000, 30000, 500, 1, 24)]:
        tr = gen(keys, versions)
        base = {}
        for ml in (50, 75, 90):
            for arm in ('arrival', 'curhist', 'heat', 'curheat', 'oracle'):
                r = run(tr, putn, keep, hours, ml, arm)
                if arm == 'arrival': base[ml] = r
                b = base[ml]
                print(f"{name}\tml{ml}\t{arm}\tbh {r['byte_hours']/b['byte_hours']:.3f}\twr {r['written']/b['written']:.3f}\tpacks {r['packs_end']}\talloc_end {r['alloc_end']/b['alloc_end']:.3f}\tfsync {r['fsync']}\tabs_bh {r['byte_hours']:.3e}\tabs_wr {r['written']:.3e}")
