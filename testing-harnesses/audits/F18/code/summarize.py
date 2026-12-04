#!/usr/bin/env python3
# Summarize F18 lane receipts (engine_lane.py + TestF18Read rows): one line per label.
# usage: python3 -I summarize.py CDC_BYTES FILE.jsonl...   (CDC_BYTES: store after CDC-only maintenance)
import json, sys
cdc = int(sys.argv[1]); lanes = {}; order = []
for fn in sys.argv[2:]:
    for l in open(fn):
        d = json.loads(l)
        lab = d.get("label")
        if lab not in lanes:
            lanes[lab] = {}; order.append(lab)
        L = lanes[lab]
        if d.get("phase") == "authority:optimize":
            L.update(wall=d["wall_s"], cpu=d["cpu_s"], rss=d["maxrss_kb"] // 1024, enc=d.get("report", {}).get("encodes"))
        elif d.get("phase") == "verify":
            L.update(final=d["alloc_auth"], total=d["alloc"], verify=d["verify_tail"][-1].split()[-1])
        elif d.get("kind") == "F18_READ":
            k = d["set"]
            L.setdefault(k, [0, 0.0, 0.0, 0]); a = L[k]
            a[0] += d["objects"]; a[1] += d["wall_s"]; a[2] = max(a[2], d["max_wall_s"]); a[3] += d["mismatch"] + d["read_errors"]
print(f"{'label':22} {'wall':>6} {'cpu':>6} {'rss':>5} {'enc':>5} {'final B':>11} {'saved%':>6} {'cur rd s':>8} {'cur max':>7} {'hist rd s':>9} {'bad':>3} verify")
for lab in order:
    L = lanes[lab]
    if "final" not in L:
        continue
    sav = 100 * (cdc - L["final"]) / cdc
    c = L.get("current", [0, 0, 0, 0]); h = L.get("history", [0, 0, 0, 0])
    print(f"{lab:22} {L.get('wall', 0):6.1f} {L.get('cpu', 0):6.1f} {L.get('rss', 0):5d} {str(L.get('enc', '-')):>5} {L['final']:11d} {sav:6.2f} "
          f"{c[1]:8.3f} {c[2]:7.3f} {h[1]:9.3f} {c[3] + h[3]:3d} {L.get('verify')}")
