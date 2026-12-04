#!/usr/bin/env python3
"""Exact small-instance model of same-key version layouts (F18 track B), from the TestF18Price matrix.

Edge cost c(t, b) = smallest trial-encoded delta of version t against version b over the measured localities
(DEFLATE trial bytes, the planner's own pricing input); root cost r(v) = zlib level-6 size of version v standalone
(a stand-in for compressed CDC chunks). A layout gives every version a parent (another version, or none = root)
with depth <= D. Costs are model bytes, not store allocation: relative comparisons only.

Layouts: exact optimum (all level assignments, 3^n or 4^n), exact optimum with the newest version a root (latest
reads replay no delta), star at newest/oldest, depth-capped forward/reverse chains, the engine's own default plan
(from an optimize report: target sha -> base prefixes, restricted to same-key bases), and an online write-time
policy (versions arrive oldest first; the newest is always a root; on arrival the previous newest becomes a delta
against it and any version whose depth would exceed D is re-encoded against the new newest), with its encode count.
usage: chain_model.py price.jsonl manifest.tsv corpus_split_dir [optimize.json [plan_out.tsv]]"""
import collections, itertools, json, sys, zlib

price, man, cdir = sys.argv[1], sys.argv[2], sys.argv[3]
rep = json.load(open(sys.argv[4])) if len(sys.argv) > 4 else None
rows = [json.loads(l) for l in open(price) if '"F18_PRICE"' in l]
fam_of, sha_of = {}, {}
for line in open(man):
    f = line.rstrip("\n").split("\t")
    if f[0] != "family" and f[2] == "V":
        sha_of[(f[0], f[3])] = f[5]
cost = collections.defaultdict(dict)
names = collections.defaultdict(dict)
for r in rows:
    fam = r["key"].split("/")[0]
    names[fam][r["ti"]] = r["target"]; names[fam][r["bi"]] = r["base"]
    k = (r["ti"], r["bi"])
    cost[fam][k] = min(cost[fam].get(k, 1 << 62), r["true_bytes"])

def layout_cost(par, c, root):
    tot = 0
    for v, p in par.items():
        tot += root[v] if p is None else c[(v, p)]
    return tot

def depth_ok(par, D):
    for v in par:
        d, u = 0, v
        while par[u] is not None:
            u = par[u]; d += 1
            if d > D: return False
    return True

def exact(n, c, root, D, force_root=None):
    best = (1 << 62, None)
    for lv in itertools.product(range(D + 1), repeat=n):
        if force_root is not None and lv[force_root] != 0: continue
        par, tot, ok = {}, 0, True
        for v in range(n):
            if lv[v] == 0:
                par[v] = None; tot += root[v]; continue
            cands = [u for u in range(n) if lv[u] == lv[v] - 1]
            if not cands: ok = False; break
            u = min(cands, key=lambda u: c[(v, u)]); par[v] = u; tot += c[(v, u)]
        if ok and tot < best[0]: best = (tot, par)
    return best

def capped_chain(n, D, reverse):
    order = list(range(n))[::-1] if reverse else list(range(n))
    par = {}
    for i, v in enumerate(order):
        par[v] = None if i % (D + 1) == 0 else order[i - 1]
    return par

def online(n, c, D):
    par, enc = {0: None}, 0
    for k in range(1, n):
        par[k] = None
        par[k - 1] = k; enc += 1
        def depth(v):
            d = 0
            while par[v] is not None: v = par[v]; d += 1
            return d
        for v in range(k - 1):
            if depth(v) > D:
                par[v] = k; enc += 1
    return par, enc

for fam in sorted(cost):
    c = cost[fam]; n = len(names[fam])
    root = {}
    for i in range(n):
        data = open(f"{cdir}/{fam}/{names[fam][i]}", "rb").read()
        root[i] = len(zlib.compress(data, 6))
    res = {"standalone": sum(root.values())}
    for D in (1, 2, 3):
        if 4 ** n > 2_000_000 and D == 3: continue
        res[f"exact_d{D}"] = exact(n, c, root, D)[0]
    res["exact_d2_newest_root"] = exact(n, c, root, 2, force_root=n - 1)[0]
    res["star_newest"] = layout_cost({v: (None if v == n - 1 else n - 1) for v in range(n)}, c, root)
    res["star_oldest"] = layout_cost({v: (None if v == 0 else 0) for v in range(n)}, c, root)
    res["chain_fwd_d2"] = layout_cost(capped_chain(n, 2, False), c, root)
    res["chain_rev_d2"] = layout_cost(capped_chain(n, 2, True), c, root)
    par, enc = online(n, c, 2)
    res["online_rev_d2"] = layout_cost(par, c, root); res["online_rev_d2_encodes"] = enc
    if rep:
        pre = {sha_of[(fam, names[fam][i])][:12]: i for i in range(n)}
        full = {sha_of[(fam, names[fam][i])]: i for i in range(n)}
        par = {i: None for i in range(n)}
        for ch in rep.get("changes", []):
            if ch["sha256"] in full and ch.get("bases"):
                bs = [pre.get(b[:12]) for b in ch["bases"]]
                if len(bs) == 1 and bs[0] is not None:
                    par[full[ch["sha256"]]] = bs[0]
                else:
                    par = None; break
        res["engine_plan"] = layout_cost(par, c, root) if par and depth_ok(par, 2) else "multi/cross-key"
    if len(sys.argv) > 5:  # plan TSV of the exact depth-2 optimum, for the engine's plan hook (ZEROS3_F18_PLAN)
        with open(sys.argv[5], "a") as pf:
            for v, u in exact(n, c, root, 2)[1].items():
                if u is not None:
                    pf.write(f"{sha_of[(fam, names[fam][v])]}\t{sha_of[(fam, names[fam][u])][:12]}\n")
    best = res["exact_d2"]
    print(json.dumps({"kind": "F18_CHAIN_MODEL", "family": fam, "versions": n, **res,
                      **{f"{k}_vs_exact_d2": round(v / best, 4) for k, v in res.items() if isinstance(v, int) and not k.endswith("encodes")}}))
