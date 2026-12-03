#!/usr/bin/env python3
"""Replay panel summary: <prefix><lane>.jsonl files (TestDF29ReplayPanel), DEFLATE-frame
lane d25-<profile> against LZRC-frame lane def-<profile>. Usage: replay_sum.py PREFIX (e.g. raw/replay-)"""
import json, os, sys
pre = sys.argv[1]
def load(lane):
    p = f"{pre}{lane}.jsonl"
    return {json.loads(x)["object"]: json.loads(x) for x in open(p)} if os.path.exists(p) else {}
for prof in ("archive", "mixed"):
    a, b = load("d25-" + prof), load("def-" + prof)
    print(f"== {prof}: whole replay median ms (helpers free); DEFLATE frames -> LZRC frames; program decodes")
    for o, r in b.items():
        if o in a:
            x = a[o]
            print(f"{o:28} depth {r['depth']}  {x['helpers_ms']:7.1f} -> {r['helpers_ms']:7.1f} ({r['helpers_ms']/x['helpers_ms']:.2f}x)"
                  f"  serial {x['serial_ms']:7.1f} -> {r['serial_ms']:7.1f}  decodes {x.get('programs')} / {r.get('programs')}")
