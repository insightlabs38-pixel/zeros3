#!/usr/bin/env python3
"""summary.py ROUNDS.jsonl: medians per project, step and arm of a bench.py run (python3 -I)."""
import json, statistics, sys
from collections import defaultdict

rows = [json.loads(l) for l in open(sys.argv[1])]
steps = ["cold", "warm", "next", "warm2", "comment", "code"]
arms = ["none", "disk", "remote", "zeros3"]
d = defaultdict(list)
checks = defaultdict(lambda: [0, 0])
for r in rows:
    if "verify" in r:
        checks["verify ok"][0] += r["verify"].get("ok", False)
        checks["verify ok"][1] += 1
    if "step" not in r:
        continue
    d[(r["project"], r["step"], r["arm"])].append(r)
    for k in ("ok", "same_outputs", "usable"):
        checks[k][0] += bool(r.get(k))
        checks[k][1] += 1
med = lambda xs: statistics.median(xs) if xs else float("nan")
for project in sorted({k[0] for k in d}):
    print(f"## {project}: wall s (host CPU s) per step, medians of {len(d[(project, 'cold', 'none')])}")
    print("| step | " + " | ".join(arms) + " | processes (zeros3) |")
    print("|---" * (len(arms) + 2) + "|")
    for s in steps:
        cells = []
        for a in arms:
            rs = d[(project, s, a)]
            cells.append(f"{med([r['wall_s'] for r in rs]):.2f} ({med([r['host_cpu_s'] for r in rs]):.1f})" if rs else "-")
        zp = {r["processes"] for r in d[(project, s, "zeros3")]}
        rp = {r["processes"] for r in d[(project, s, "remote")]}
        print(f"| {s} | " + " | ".join(cells) + f" | {'; '.join(sorted(zp))}{'' if zp == rp else ' (remote: ' + '; '.join(sorted(rp)) + ')'} |")
    sizes = {a: med([r["cache_bytes"] for r in d[(project, "code", a)]]) / 1e6 for a in arms[1:]}
    v1 = {a: med([r["cache_bytes"] for r in d[(project, "warm", a)]]) / 1e6 for a in arms[1:]}
    print("store MB after release 1 / after all steps: " + ", ".join(f"{a} {v1[a]:.2f} / {sizes[a]:.2f}" for a in arms[1:]))
    ccpu = {a: med([sum(r["cache_cpu_s"] for st in steps for r in d[(project, st, a)] if r["round"] == rnd)
                    for rnd in {r["round"] for r in d[(project, "cold", a)]}]) for a in ("remote", "zeros3")}
    print("cache server CPU s over all steps (median of rounds): " + ", ".join(f"{a} {v:.2f}" for a, v in ccpu.items()))
    for s in ("cold", "next", "comment", "code"):
        z = [r["zeros3"] for r in d[(project, s, "zeros3")]]
        if z:
            put, sent = med([x["cas_put_bytes"] for x in z]), med([x["sent_bytes"] for x in z])
            print(f"zeros3 {s}: Bazel put {put / 1e6:.2f} MB, the store was sent {sent / 1e6:.2f} MB ({100 * sent / max(put, 1):.1f}%); "
                  f"lookup {med([x['lookup_us'] / max(x['lookups'], 1) for x in z]) / 1e3:.2f} ms, commit {med([x['commit_us'] / max(x['commits'], 1) for x in z]) / 1e3:.2f} ms each, {med([x['commits'] for x in z]):.0f} commits")
    print()
print("checks: " + ", ".join(f"{k} {a}/{n}" for k, (a, n) in checks.items()))
