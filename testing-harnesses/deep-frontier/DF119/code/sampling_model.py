#!/usr/bin/env python3
"""DF119 B: periodic remote checking, modeled (not an engine mode).

Measured input: raw/lab-full.jsonl (go 240 MB history): object counts and the
GET bytes of each create/verify/restore. Everything else is arithmetic and is
labelled as a model. Compares, per check cycle over N remote objects:
  full     every object read whole (DF38 contract; what create/verify/restore do)
  rolling  oldest-first, a fraction f of objects per cycle (restic n/t style)
  sample   a uniform random fraction f per cycle (restic x% style, Pastiche spot check)
Usage: python3 -I sampling_model.py raw/lab-full.jsonl
"""
import json
import math
import sys
from math import comb


def p_detect(n, d, k):
    """P(a uniform sample of k of n objects contains at least one of d bad)."""
    if k >= n or d == 0:
        return 1.0 if d and k else 0.0
    return 1.0 - comb(n - d, k) / comb(n, k)


rows = [json.loads(l) for l in open(sys.argv[1])]
print("# measured: remote GET bytes per operation / object bytes the artifact names (arm new, round 0)")
seen = set()
for r in rows:
    k = (r["family"], r["step"])
    if r["arm"] != "new" or r["round"] != 0 or k in seen:
        continue
    seen.add(k)
    rep = r.get("rep") or {}
    ob = rep.get("object_bytes")
    if ob:
        print(f"{r['step']:8} objects {rep['objects']:3d}  object_bytes {ob:10d}  get_bytes {r['get_bytes']:10d}  ratio {r['get_bytes']/ob:.4f}")
    elif r["step"] in ("V4", "RR4", "RL4", "Vb4"):
        print(f"{r['step']:8} get_bytes {r['get_bytes']:10d}")

print()
print("# model: one damaged object among N (d=1) or d damaged, fraction f checked per cycle")
print("# cols: N d f | sample: P(detect in 1 cycle) E[cycles to detect] P(missed after 10 cycles) | rolling: worst cycles to detect, max proof age (cycles)")
for n in (11, 1000, 100000):
    for d in (1, 3):
        for f in (0.01, 0.1, 0.25):
            k = max(1, round(f * n))
            p = p_detect(n, d, k)
            miss10 = (1 - p) ** 10
            worst = math.ceil(n / k)
            print(f"N={n:6d} d={d} f={f:4.2f} | sample p={p:.3f} E={1/p:7.1f} miss10={miss10:.3f} | rolling worst={worst:4d} age={worst:4d}")
print()
print("# bytes over a span of 1/f cycles are the same for rolling and full-once;")
print("# neither proves an individual unread object now: only a full read does (restore/verify keep it).")
