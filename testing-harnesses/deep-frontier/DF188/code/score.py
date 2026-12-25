#!/usr/bin/env python3
"""score.py FILE: medians per input, task and arm of holdout.sh's lines, with the range of the rounds."""
import json, statistics as st, sys
rows = [json.loads(l) for l in open(sys.argv[1])]
for inp in dict.fromkeys(r["input"] for r in rows):
    for task in dict.fromkeys(r["task"] for r in rows):
        base = None
        for arm in ("pin", "pin2", "cand"):
            x = [r for r in rows if (r["input"], r["task"], r["arm"]) == (inp, task, arm)]
            m = {k: st.median(r[k] for r in x) for k in ("ms", "cpu_ms", "written", "requests", "mixed", "looks")}
            base = base or m
            q = " ".join(f"{k} x{m[k] / base[k]:.3f}" for k in ("ms", "cpu_ms", "written") if base[k])
            lo, hi = min(r["ms"] for r in x), max(r["ms"] for r in x)
            print(f"{inp[:14]:14} {task:14} {arm:5} n={x[0]['objects']:<5} {m['ms']:8.1f} ms [{lo:.0f}-{hi:.0f}] cpu {m['cpu_ms']:6.0f} ms written {m['written'] / 1e6:6.2f} MB req {m['requests']:5.0f} mixed {m['mixed']:.0f}/{m['looks']:.0f} | {q}")
