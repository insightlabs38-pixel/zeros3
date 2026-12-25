#!/usr/bin/env python3
"""Medians of lab.py's lines, by arm and lane; (min-max) for operations a second."""
import json, sys, statistics as st
rows = [json.loads(l) for l in open(sys.argv[1])]
for s in dict.fromkeys(r["set"] for r in rows):
    for arm in dict.fromkeys(r["arm"] for r in rows if r["set"] == s):
        x = [r for r in rows if r["set"] == s and r["arm"] == arm]
        m = lambda f: st.median(f(r) for r in x)
        if s == "attach":
            for n in sorted({r["objects"] for r in x}):
                y = [r for r in x if r["objects"] == n]
                print(f"{s} {n} {arm}: start {st.median(r['start_ms'] for r in y)} ms, scan {st.median(r.get('scan_ms', 0) for r in y)} ms, peak {st.median(r['peak_mb'] for r in y)} MB")
            continue
        print(f"{s} {arm}: peak {m(lambda r: r['peak_mb']):.0f} MB, CPU {m(lambda r: r['cpu']):.1f} s, {len(x)} runs")
        for l in x[0]["lanes"]:
            q = [r["lanes"][l] for r in x]
            bad = {}
            for r in q:
                for k, v in r["status"].items():
                    if not k.endswith(" 200"): bad[k] = bad.get(k, 0) + v
            print(f"   {l:6} {st.median(r['ops'] for r in q):9.1f} op/s ({min(r['ops'] for r in q):.1f}-{max(r['ops'] for r in q):.1f}) {st.median(r['mb'] for r in q):7.1f} MB/s"
                  f"  p50 {st.median(r['P50'] for r in q):8.2f}  p99 {st.median(r['P99'] for r in q):8.2f} ms  {bad or ''}")
