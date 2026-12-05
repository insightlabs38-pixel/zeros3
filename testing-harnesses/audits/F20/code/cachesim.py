#!/usr/bin/env python3
"""F20 metadata-only replay of the plan-cache request stream under capacity (model, not a measurement).
The request stream is the static lane's event log (one executable, so every miss is compulsory, capacity or
complete-pass eviction): each hit or miss is a request for an entry of a kind and size (size from its put).
A non-compulsory miss is charged the kind's modeled regeneration CPU: (optimize CPU of static-noX - static) /
requests of kind X in the static log, floored at 0 (D, E, N measured within noise). The model is calibrated
against the measured 8 MiB lane (static-b8) and reported next to it.
Policies, each at the same byte budget:
  lru            least recently used, trimmed when a put exceeds the budget (the engine's budget trim)
  lru+sweep      lru, and every complete pass evicts the entries it did not request (the engine's DF28 rule)
  gds            GreedyDual-Size with cost: priority = L + cost/size, evict the lowest, L rises to the evicted priority
  gds+sweep      gds with the complete-pass sweep
  belady         hindsight: evict the entry whose next request is furthest (never = infinity); with variable sizes
                 this is a strong heuristic bound, not a proven optimum. Not deployable.
usage: python3 -I cachesim.py LANES_DIR OUT.tsv [budget_MiB ...]"""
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
cost = {}
for x in "FDEPLSRN":
    c = cpu(f"static-no{x}")
    cost[x] = max(0.0, (c - base)) / cnt[x] if c is not None and cnt[x] else 0.0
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
    def pr(k, i, c, s):
        if policy == "gds":
            return L + c / max(1, s)
        if policy == "belady":
            return -nxt[i]
        return i
    for i, k in enumerate(reqs):
        while pi < len(passes) and passes[pi][0] == i:
            if sweep and passes[pi][1]:
                for kk in [kk for kk in prio if kk not in inpass]:
                    used -= size[kk]; del prio[kk]
            bytepass += used
            inpass = set(); pi += 1
        inpass.add(k)
        s, c = size[k], cost[kindof[k]]
        if k in prio:
            hits += 1
            prio[k] = pr(k, i, c, s); heapq.heappush(heap, (prio[k], i, k))
            continue
        if k in seen:
            misses += 1; regen += c
        seen.add(k)
        if s > budget or (policy == "belady" and nxt[i] == INF):
            continue        # too big, or (hindsight) never requested again: not admitted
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
    for pol, sw in (("lru", False), ("lru", True), ("gds", False), ("gds", True), ("belady", False)):
        h, m, r, bp = sim(pol, B, sw)
        rows.append((b, pol + ("+sweep" if sw else ""), h, m, round(r, 1), round(bp / 2**20, 1)))
with open(OUT, "w") as f:
    f.write("budget_MiB\tpolicy\thits\tnon_compulsory_misses\tmodeled_regen_cpu_s\tresident_MiB_passes\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
    f.write(f"# per-kind modeled cost (s per request): {json.dumps({k: round(v, 5) for k, v in cost.items()})}\n")
    f.write(f"# calibration: measured static {base:.1f} s, static-b8 {cpu('static-b8') or 0:.1f} s, "
            f"static-b8-ret {cpu('static-b8-ret') or 0:.1f} s (excess over static = measured regeneration at 8 MiB)\n")
print(open(OUT).read())
