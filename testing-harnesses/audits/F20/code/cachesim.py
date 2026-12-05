#!/usr/bin/env python3
"""F20 metadata-only replay of the plan-cache request stream under capacity (model, not a measurement).
The request stream is the static lane's event log (one executable, so every miss is compulsory, capacity or
complete-pass eviction): each hit or miss is a request for an entry of a kind and size (size from its put).
A non-compulsory miss is charged the kind's modeled regeneration CPU: (optimize CPU of static-noX - static) /
requests of kind X in the static log, floored at 0 (D, E, N measured within noise). The model is calibrated
against the measured 8 MiB lane (static-b8) and reported next to it.
Policies, each at the same byte budget:
  engine         the DF24/DF28 rule: a pass never evicts while it runs; a new entry is written only if it fits
                 (else skipped); at pass end unused entries are evicted, all of them after a complete pass, else
                 least recently used first down to the budget less the bytes refused
  lru            least recently used, trimmed when a put exceeds the budget
  lru+sweep      lru, and every complete pass evicts the entries it did not request (the engine's DF28 rule)
  gds            GreedyDual-Size with cost: priority = L + cost/size, evict the lowest, L rises to the evicted priority
  gds+sweep      gds with the complete-pass sweep
  engine-value   the engine rule with research patch 4 (ZEROS3_F20_EVICT=value): when a new entry does not fit,
                 entries present at pass start of strictly lower kind rank are evicted (lowest rank, then least
                 recently used) if that frees enough; rank N,E,D < F < L < R < P < S
  belady         hindsight: evict the entry whose next request is furthest (never = infinity); with variable sizes
                 this is a strong heuristic bound, not a proven optimum. Not deployable.
  belady-cost    hindsight: evict the entry with the lowest (cost / size) / (distance to its next request);
                 a cost-aware heuristic bound, not a proven optimum. Not deployable.
usage: [F20_COSTMODEL=request|byte] python3 -I cachesim.py LANES_DIR OUT.tsv [budget_MiB ...]"""
import collections, heapq, json, os, sys
D, OUT = sys.argv[1], sys.argv[2]
BUD = [float(x) for x in sys.argv[3:]] or [1, 2, 4, 8, 16, 32, 256]

def cpu(l):
    p = os.path.join(D, f"lane-{l}.jsonl")
    if not os.path.exists(p):
        return None
    return sum(json.loads(x).get("cpu_s", 0) for x in open(p) if '"optimize"' in x)

# request stream
reqs, size, kindof = [], {}, {}
passes = []            # index into reqs where each pass ends, and whether complete
for line in open(os.path.join(D, "pclog-static.txt")):
    f = line.split()
    if not f:
        continue
    if f[0] == "end":
        passes.append((len(reqs), f[-1] == "true"))
    elif f[0] in ("hit", "miss"):
        reqs.append(f[2]); kindof[f[2]] = f[1]
    elif f[0] == "put":
        size[f[2]] = int(f[4]); kindof[f[2]] = f[1]
reqs = [k for k in reqs]
for k in reqs:
    size.setdefault(k, 0)
cnt = collections.Counter(kindof[k] for k in reqs)
base = cpu("static")
MODEL = os.environ.get("F20_COSTMODEL", "request")   # request: kind value / requests; byte: kind value / requested bytes
byt = collections.Counter()
for k in reqs:
    byt[kindof[k]] += size[k]
cost = {}
for x in "FDEPLSRN":
    c = cpu(f"static-no{x}")
    v = max(0.0, (c - base)) if c is not None else 0.0
    cost[x] = (v / cnt[x] if cnt[x] else 0.0) if MODEL == "request" else (v / byt[x] if byt[x] else 0.0)
def ecost(k):
    return cost[kindof[k]] * (1 if MODEL == "request" else size[k])
# next-use index for hindsight policies
nxt = [0] * len(reqs)
last = {}
for i in range(len(reqs) - 1, -1, -1):
    nxt[i] = last.get(reqs[i], float("inf")); last[reqs[i]] = i
INF = float("inf")

def sim(policy, budget, sweep):
    """Lazy-deletion heap: an entry's live priority is in prio; stale heap items are skipped."""
    prio, heap = {}, []
    used = 0
    seen = set()
    regen = 0.0; misses = 0; hits = 0; bytepass = 0
    L = 0.0
    pi = 0
    inpass = set()
    skipped = 0
    nextuse = {}
    RANK = {"N": 0, "E": 0, "D": 0, "F": 1, "L": 2, "R": 3, "P": 4, "S": 5}
    startset = set()
    eng = policy.startswith("engine")
    def blk(n):
        return (n + 4095) & ~4095 if eng else n
    def pr(k, i, c, s):
        if policy == "gds":
            return L + c / max(1, s)
        if policy == "belady":
            return -nxt[i]
        return i
    for i, k in enumerate(reqs):
        while pi < len(passes) and passes[pi][0] == i:
            if eng:
                complete = passes[pi][1]
                target = 0 if complete else max(budget - skipped, 0)
                for kk in sorted((kk for kk in prio if kk not in inpass), key=prio.get):
                    if used <= target:
                        break
                    used -= blk(size[kk]); del prio[kk]
                skipped = 0
            elif sweep and passes[pi][1]:
                for kk in [kk for kk in prio if kk not in inpass]:
                    used -= size[kk]; del prio[kk]
            bytepass += used
            inpass = set(); pi += 1
            startset = set(prio)
        inpass.add(k)
        nextuse[k] = nxt[i]
        s, c = size[k], ecost(k)
        if k in prio:
            hits += 1
            prio[k] = pr(k, i, c, s); heapq.heappush(heap, (prio[k], i, k))
            continue
        if k in seen:
            misses += 1; regen += c
        seen.add(k)
        if eng:
            if policy == "engine-value" and used + blk(s) > budget:
                r = RANK[kindof[k]]
                cand = sorted((kk for kk in prio if kk in startset and RANK[kindof[kk]] < r),
                              key=lambda kk: (RANK[kindof[kk]], prio[kk]))
                if used + blk(s) - sum(blk(size[kk]) for kk in cand) <= budget:
                    for kk in cand:
                        if used + blk(s) <= budget:
                            break
                        used -= blk(size[kk]); del prio[kk]; startset.discard(kk)
            if used + blk(s) > budget:
                skipped += blk(s)
                continue
            prio[k] = i; used += blk(s)
            continue
        if s > budget or (policy.startswith("belady") and nxt[i] == INF):
            continue        # too big, or (hindsight) never requested again: not admitted
        if policy == "belady-cost":
            while used + s > budget and prio:
                v = min(prio, key=lambda kk: (ecost(kk) / max(1, size[kk])) / (nextuse[kk] - i))
                used -= size[v]; del prio[v]
            prio[k] = i; used += s
            continue
        while used + s > budget and prio:
            p, _, v = heapq.heappop(heap)
            if prio.get(v) != p:
                continue
            if policy == "gds":
                L = p
            used -= size[v]; del prio[v]
        prio[k] = pr(k, i, c, s); heapq.heappush(heap, (prio[k], i, k))
        used += s
    while pi < len(passes):
        bytepass += used; pi += 1
    return hits, misses, regen, bytepass

rows = []
for b in BUD:
    B = int(b * 2**20)
    for pol, sw in (("engine", False), ("engine-value", False), ("lru", False), ("lru", True), ("gds", False), ("gds", True), ("belady", False), ("belady-cost", False)):
        h, m, r, bp = sim(pol, B, sw)
        rows.append((b, pol + ("+sweep" if sw else ""), h, m, round(r, 1), round(bp / 2**20, 1)))
with open(OUT, "w") as f:
    f.write("budget_MiB\tpolicy\thits\tnon_compulsory_misses\tmodeled_regen_cpu_s\tresident_MiB_passes\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
    f.write(f"# cost model {MODEL}: per-kind cost (s per {'request' if MODEL == 'request' else 'requested byte'}): {json.dumps({k: float(f'{v:.3g}') for k, v in cost.items()})}\n")
    f.write(f"# calibration: measured static {base:.1f} s, static-b8 {cpu('static-b8') or 0:.1f} s, "
            f"static-b8-ret {cpu('static-b8-ret') or 0:.1f} s (excess over static = measured regeneration at 8 MiB)\n")
print(open(OUT).read())
