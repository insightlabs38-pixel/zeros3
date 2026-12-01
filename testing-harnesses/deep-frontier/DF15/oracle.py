#!/usr/bin/env python3
"""Exact DF15 segmentation-and-reuse oracle over a registered catalog.

Each object is a path from 0 to its length through catalog intervals.
An interval names a content; a content is paid once (record payload,
header and index entry) however often it is used; each used interval
pays one root member. The MILP is exact for this additive surrogate
within the finite catalog. Native allocation is measured separately.
"""
import argparse, itertools, json, random, sys, time
from collections import defaultdict
import highspy
import numpy as np


def solve_milp(cat, time_limit=900.0, relax=False):
    edges, costs, ref = cat["edges"], cat["costs"], cat["ref"]
    used = sorted({e[3] for e in edges})
    ycol = {c: len(edges) + i for i, c in enumerate(used)}
    n = len(edges) + len(used)
    h = highspy.Highs()
    h.setOptionValue("output_flag", False)
    h.setOptionValue("time_limit", float(time_limit))
    h.setOptionValue("mip_rel_gap", 0.0)
    h.setOptionValue("mip_abs_gap", 0.0)
    h.setOptionValue("threads", 1)
    inf = highspy.kHighsInf
    obj = np.array([float(ref)] * len(edges) + [float(costs[c]) for c in used])
    h.addVars(n, np.zeros(n), np.ones(n))
    h.changeColsCost(n, np.arange(n, dtype=np.int32), obj)
    if not relax:
        h.changeColsIntegrality(n, np.arange(n, dtype=np.int32), np.array([highspy.HighsVarType.kInteger] * n))
    flow = defaultdict(lambda: defaultdict(float))
    for i, (j, a, b, c) in enumerate(edges):
        flow[(j, a)][i] -= 1.0
        flow[(j, b)][i] += 1.0
    for (j, p), row in flow.items():
        rhs = -1.0 if p == 0 else (1.0 if p == cat["lens"][j] else 0.0)
        idx = np.array(list(row.keys()), dtype=np.int32)
        h.addRow(rhs, rhs, len(idx), idx, np.array(list(row.values())))
    for i, e in enumerate(edges):
        h.addRow(-inf, 0.0, 2, np.array([i, ycol[e[3]]], dtype=np.int32), np.array([1.0, -1.0]))
    t = time.process_time()
    h.run()
    cpu = time.process_time() - t
    info = h.getInfo()
    sol = h.getSolution().col_value
    status = h.modelStatusToString(h.getModelStatus())
    chosen = [i for i in range(len(edges)) if sol[i] > 0.5]
    bound = info.mip_dual_bound if not relax else info.objective_function_value
    return {"status": status, "objective": info.objective_function_value, "bound": bound, "cpu_s": cpu,
            "edges": chosen if not relax else None}


def evaluate(cat, chosen):
    """True surrogate cost of an edge selection (contents paid once)."""
    edges, costs = cat["edges"], cat["costs"]
    contents = {edges[i][3] for i in chosen}
    return sum(costs[c] for c in contents) + cat["ref"] * len(chosen), len(contents)


def paths_from_ends(cat, ends_by_obj):
    index = {(e[0], e[1], e[2]): i for i, e in enumerate(cat["edges"])}
    chosen = []
    for j, ends in enumerate(ends_by_obj):
        at = 0
        for e in ends:
            chosen.append(index[(j, at, e)])
            at = e
    return chosen


def baseline_ends(cat, name):
    flat, out = cat["baselines"][name], []
    i = 0
    while i < len(flat):
        k = flat[i]
        out.append(flat[i + 1:i + 1 + k])
        i += 1 + k
    return out


def dp(cat, order, share=True):
    """Sequential shortest paths: earlier activated contents are free."""
    edges, costs, ref = cat["edges"], cat["costs"], cat["ref"]
    by_obj = defaultdict(list)
    for i, e in enumerate(edges):
        by_obj[e[0]].append(i)
    active, chosen = set(), []
    for j in order:
        out = defaultdict(list)
        nodes = {0, cat["lens"][j]}
        for i in by_obj[j]:
            out[edges[i][1]].append(i)
            nodes.add(edges[i][1]); nodes.add(edges[i][2])
        best = {0: (0, None)}
        for p in sorted(nodes):
            if p not in best:
                continue
            for i in out[p]:
                c = edges[i][3]
                w = best[p][0] + ref + (0 if (share and c in active) else costs[c])
                q = edges[i][2]
                if q not in best or w < best[q][0]:
                    best[q] = (w, i)
        p, path = cat["lens"][j], []
        while p != 0:
            i = best[p][1]
            path.append(i)
            p = edges[i][1]
        path.reverse()
        chosen += path
        if share:
            active |= {edges[i][3] for i in path}
    return chosen


def selftest(trials=300, seed=15):
    rng = random.Random(seed)
    for t in range(trials):
        objs, lens, edges = rng.randint(2, 3), [], []
        for j in range(objs):
            bounds = sorted(rng.sample(range(1, 40), rng.randint(2, 5)))
            n = 40
            lens.append(n)
            pts = [0] + bounds + [n]
            for a, b in itertools.combinations(pts, 2):
                if rng.random() < 0.7 or (pts.index(b) == pts.index(a) + 1):
                    edges.append([j, a, b, rng.randint(0, 6) if rng.random() < 0.5 else 100 + len(edges)])
        ids = sorted({e[3] for e in edges})
        remap = {c: i for i, c in enumerate(ids)}
        for e in edges:
            e[3] = remap[e[3]]
        cat = {"edges": edges, "costs": [rng.randint(10, 400) for _ in ids], "ref": rng.randint(0, 40), "lens": lens}
        milp = solve_milp(cat)
        per = []
        for j in range(objs):
            ej = [i for i, e in enumerate(edges) if e[0] == j]
            paths = []
            def walk(p, acc):
                if p == lens[j]:
                    paths.append(list(acc)); return
                for i in ej:
                    if edges[i][1] == p:
                        walk(edges[i][2], acc + [i])
            walk(0, [])
            per.append(paths)
        best = min(evaluate(cat, sum(combo, []))[0] for combo in itertools.product(*per))
        if abs(best - milp["objective"]) > 1e-6:
            raise SystemExit(f"trial {t}: milp {milp['objective']} != exhaustive {best}")
    print(json.dumps({"selftest_trials": trials, "agree": True}))


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("catalog", nargs="*")
    ap.add_argument("--selftest", action="store_true")
    ap.add_argument("--time-limit", type=float, default=900.0)
    ap.add_argument("--solutions", default="")
    ap.add_argument("--ref", type=int, default=None)
    args = ap.parse_args()
    if args.selftest:
        selftest()
    for path in args.catalog:
        cat = json.load(open(path))
        if args.ref is not None:
            cat["ref"] = args.ref
        row = {"name": cat["name"], "lens": cat["lens"], "edges": len(cat["edges"]), "contents": len(cat["costs"]),
               "ref": cat["ref"], "reference_bytes": cat["reference_bytes"]}
        sols = {}
        for name in sorted(cat["baselines"]):
            try:
                ch = paths_from_ends(cat, baseline_ends(cat, name))
            except KeyError:  # a record above the 256 KiB native maximum
                row[name] = None
                continue
            row[name], _ = evaluate(cat, ch)
            sols[name] = ch
        n = len(cat["lens"])
        for name, ch in [("dp_alone", dp(cat, range(n), share=False)), ("dp_forward", dp(cat, range(n))),
                         ("dp_reverse", dp(cat, reversed(range(n))))]:
            row[name], row[name + "_records"] = evaluate(cat, ch)
            sols[name] = ch
        lp = solve_milp(cat, args.time_limit, relax=True)
        row["lp_bound"], row["lp_cpu_s"] = lp["objective"], lp["cpu_s"]
        milp = solve_milp(cat, args.time_limit)
        row["milp"], row["milp_bound"], row["milp_status"], row["milp_cpu_s"] = milp["objective"], milp["bound"], milp["status"], milp["cpu_s"]
        row["milp_records"] = evaluate(cat, milp["edges"])[1]
        sols["milp"] = milp["edges"]
        print(json.dumps(row), flush=True)
        if args.solutions:
            out = {}
            for name, ch in sols.items():
                ends = [[] for _ in cat["lens"]]
                for i in ch:
                    ends[cat["edges"][i][0]].append(cat["edges"][i][2])
                out[name] = [sorted(e) for e in ends]
            json.dump(out, open(f"{args.solutions}/{cat['name']}.sol.json", "w"))


if __name__ == "__main__":
    main()
