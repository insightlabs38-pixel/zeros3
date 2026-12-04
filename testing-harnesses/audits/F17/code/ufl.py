#!/usr/bin/env python3
"""F17 track A solver: dictionary facility location over a cost matrix written by TestF17Ctx (mode matrix).

  min  sum_j open_j y_j + sum_ij c_ij x_ij   s.t.  sum_j x_ij = 1,  x_ij <= y_j,  sum_j y_j <= M  (M optional)

Methods: single-facility baselines (none, engine, cover), the extension rule (each record to its extension
group's dictionary), the codec-space k-means rule (each record to the cheapest dictionary of the last Lloyd
round), greedy add, greedy + local search (add/drop/swap), and the exact optimum by HiGHS MILP over the same
candidate set (the oracle: exact for these candidates, not over all possible dictionaries). Every method writes
assign-<tag>.json for the independent Go evaluator, which recodes, decodes and re-sums.
usage: python3 ufl.py DIR/<family> OUT.jsonl [M,...]"""
import json, sys, time
from pathlib import Path
import numpy as np

D = Path(sys.argv[1]); OUT = sys.argv[2]
MS = [int(x) for x in sys.argv[3].split(",")] if len(sys.argv) > 3 else []
inst = json.load(open(D / "instance.json"))
n, F = inst["records"], inst["facilities"]
m = len(F)
C = np.fromfile(D / "costs.bin", dtype="<i4").astype(np.int64).reshape(m, n)
O = np.array([f["open"] for f in F], dtype=np.int64)
names = [f["name"] for f in F]
frame = inst["record_framing"] * n

def total(assign):
    used = sorted(set(assign.tolist()))
    return int(C[assign, np.arange(n)].sum() + O[used].sum() + frame), used

rows = []
def emit(tag, assign, secs, extra=None):
    t, used = total(assign)
    r = {"family": inst["family"], "tag": tag, "total_model": t, "dicts": sum(1 for j in used if O[j] > 0),
         "facilities": [names[j] for j in used][:40], "solve_s": round(secs, 3), "records": n, "record_logical": inst["record_logical"]}
    if extra: r.update(extra)
    rows.append(r)
    json.dump({"assign": assign.tolist()}, open(D / f"assign-{tag}.json", "w"))
    print(f"{tag:24s} {t:>12,d}  dicts={r['dicts']:3d}  {secs:7.2f}s")

def best_of(S):
    S = list(S)
    sub = C[S]
    return np.array(S)[sub.argmin(axis=0)]

for nm in ("none", "engine", "cover"):
    if nm in names:
        emit(nm, np.full(n, names.index(nm)), 0.0)

# extension rule: record -> its extension group's dictionary ("(rest)" for small extensions), none if absent
ext_of = {e: i for i, e in enumerate(inst["exts"])}
ext_fac = {nm[4:]: j for j, nm in enumerate(names) if nm.startswith("ext:")}
if ext_fac:
    a = np.empty(n, dtype=np.int64)
    rest = ext_fac.get("(rest)", names.index("cover"))
    for i in range(n):
        a[i] = ext_fac.get(inst["exts"][inst["rec_ext"][i]], rest)
    emit("ext-rule", a, 0.0)
    emit("ext-best", best_of(list(ext_fac.values()) + [0]), 0.0)

# codec-space k-means rule: the last Lloyd round's dictionaries, each record to its cheapest (plus "none")
ks = sorted({int(nm.split(".")[0][2:]) for nm in names if nm.startswith("km")})
for k in ks:
    last = max(int(nm.split(".")[1][1:]) for nm in names if nm.startswith(f"km{k}."))
    S = [j for j, nm in enumerate(names) if nm.startswith(f"km{k}.r{last}.")]
    emit(f"km{k}", best_of(S + [0]), 0.0)

def greedy(maxM=None, start=None):
    S = list(start or [0])
    cur = C[S].min(axis=0)
    while True:
        if maxM and sum(1 for j in S if O[j] > 0) >= maxM:
            break
        gain = (np.maximum(cur[None, :] - C, 0).sum(axis=1) - O)
        gain[S] = -1
        j = int(gain.argmax())
        if gain[j] <= 0:
            break
        S.append(j); cur = np.minimum(cur, C[j])
    return S

def objS(S):
    return int(C[S].min(axis=0).sum() + O[S].sum())

def local(S, maxM=None):
    S = list(S); best = objS(S); improved = True
    while improved:
        improved = False
        for j in range(m):                      # add
            if j in S or (maxM and sum(1 for x in S if O[x] > 0) >= maxM and O[j] > 0): continue
            v = objS(S + [j])
            if v < best: S, best, improved = S + [j], v, True
        for j in list(S):                       # drop
            if len(S) == 1: break
            T = [x for x in S if x != j]; v = objS(T)
            if v < best: S, best, improved = T, v, True
        for j in list(S):                       # swap
            for k in range(m):
                if k in S: continue
                T = [x for x in S if x != j] + [k]
                if maxM and sum(1 for x in T if O[x] > 0) > maxM: continue
                v = objS(T)
                if v < best: S, best, improved = T, v, True; break
    return S

for M in [None] + MS:
    sfx = "" if M is None else f"-M{M}"
    t0 = time.time(); S = greedy(M); emit("greedy" + sfx, best_of(S), time.time() - t0)
    t0 = time.time(); S2 = local(S, M); emit("greedy-ls" + sfx, best_of(S2), time.time() - t0)

def milp(maxM=None, tl=600):
    import highspy
    h = highspy.Highs(); h.setOptionValue("output_flag", False); h.setOptionValue("time_limit", float(tl))
    h.setOptionValue("mip_rel_gap", 0.0)
    inf = highspy.kHighsInf
    # y_j (m), then x_ij for i in records, j in facilities: index m + i*m + j (dense; fine at these sizes)
    nv = m + n * m
    cost = np.concatenate([O.astype(float), C.T.reshape(-1).astype(float)])
    lo = np.zeros(nv); hi = np.ones(nv)
    h.addVars(nv, lo, hi)
    h.changeColsCost(nv, np.arange(nv, dtype=np.int32), cost)
    h.changeColsIntegrality(m, np.arange(m, dtype=np.int32), np.array([highspy.HighsVarType.kInteger] * m))
    # sum_j x_ij = 1  (x continuous: integral y makes the optimal x integral)
    starts = (np.arange(n) * m).astype(np.int32)
    idx = (m + np.arange(n * m)).astype(np.int32)
    h.addRows(n, np.ones(n), np.ones(n), n * m, starts, idx, np.ones(n * m))
    # x_ij - y_j <= 0  (strong formulation)
    nr = n * m
    starts = (np.arange(nr) * 2).astype(np.int32)
    idx = np.empty(2 * nr, dtype=np.int32)
    idx[0::2] = m + np.arange(nr); idx[1::2] = np.tile(np.arange(m), n)
    val = np.empty(2 * nr); val[0::2] = 1.0; val[1::2] = -1.0
    h.addRows(nr, np.full(nr, -inf), np.zeros(nr), 2 * nr, starts, idx, val)
    if maxM:
        S = [j for j in range(m) if O[j] > 0]
        h.addRow(-inf, float(maxM), len(S), np.array(S, dtype=np.int32), np.ones(len(S)))
    h.run()
    sol = np.array(h.getSolution().col_value)
    info = h.getInfo()
    y = sol[:m] > 0.5
    S = [j for j in range(m) if y[j]]
    status = h.modelStatusToString(h.getModelStatus())
    return S, status, info.mip_dual_bound, info.objective_function_value

for M in [None] + MS:
    sfx = "" if M is None else f"-M{M}"
    t0 = time.time(); S, st, lb, ob = milp(M)
    emit("milp" + sfx, best_of(S), time.time() - t0, {"status": st, "dual_bound": lb + frame, "milp_obj": ob + frame})

with open(OUT, "a") as f:
    for r in rows: f.write(json.dumps(r) + "\n")
