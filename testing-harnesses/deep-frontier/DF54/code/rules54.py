#!/usr/bin/env python3
"""DF54 frozen rules R1-R7 (FROZEN.md) over h54.sh output. usage: rules54.py OUTDIR"""
import glob, json, statistics, sys


def load(path):
    ep, fin = [], None
    for l in open(path):
        r = json.loads(l)
        if r.get("phase") == "verify-deep":
            fin = r
        elif "epoch" in r:
            ep.append(r)
    return ep, fin


runs = {"base": [], "cand": []}
for p in sorted(glob.glob(sys.argv[1] + "/h54-*-*.jsonl")):
    runs[p.rsplit("-", 1)[1][:-6]].append(load(p))
assert len(runs["base"]) == 2 and len(runs["cand"]) == 2, {k: len(v) for k, v in runs.items()}
for k, rs in runs.items():
    for ep, fin in rs:
        assert len(ep) == 14 and fin is not None, (k, len(ep))

med = lambda xs: statistics.median(xs)
B, C = runs["base"], runs["cand"]
out, ok = [], True


def rule(name, passed, detail):
    global ok
    ok &= passed
    out.append(f"{name} {'PASS' if passed else 'FAIL'}: {detail}")


# R1
ver = [fin["retained_versions"] for _, fin in B + C]
rule("R1", all(fin["ok"] for _, fin in B + C) and all(v == ver[0] for v in ver) and min(min(v.values()) for v in ver) > 0,
     f"verify-deep {[fin['ok'] for _, fin in B + C]}, retained {ver[0]}")
# R2
fa = lambda rs: med([ep[-1]["alloc_auth"] for ep, _ in rs])
r_final = fa(C) / fa(B)
r_ep = [med([ep[i]["alloc_auth"] for ep, _ in C]) / med([ep[i]["alloc_auth"] for ep, _ in B]) for i in range(14)]
rule("R2", abs(r_final - 1) <= .01 and all(abs(x - 1) <= .03 for x in r_ep),
     f"final {r_final:.4f}, epochs {min(r_ep):.4f}..{max(r_ep):.4f}")
# R3
mc = lambda rs: med([sum(e["maint_cpu_s"] for e in ep) for ep, _ in rs])
rule("R3", mc(C) / mc(B) <= .90, f"maint CPU {mc(C):.1f} / {mc(B):.1f} = {mc(C) / mc(B):.3f} "
     f"(reps base {[round(sum(e['maint_cpu_s'] for e in ep), 1) for ep, _ in B]}, cand {[round(sum(e['maint_cpu_s'] for e in ep), 1) for ep, _ in C]})")
# R4
hw = lambda rs: med([max(e["hwm"] for e in ep) for ep, _ in rs])
rule("R4", hw(C) / hw(B) <= 1.05, f"peak RSS {hw(C) / 2**20:.0f} / {hw(B) / 2**20:.0f} MiB = {hw(C) / hw(B):.3f}")
# R5
cb = lambda rs: med([ep[-1]["cum_epoch_bytes"] for ep, _ in rs])
fl = lambda rs: med([ep[-1]["alloc"] for ep, _ in rs])
rule("R5", cb(C) / cb(B) <= 1.10 and fl(C) <= fl(B) * 1.10 + (4 << 20),
     f"cumulative epoch-bytes {cb(C) / cb(B):.3f}, final alloc {fl(C) / 1e6:.1f} / {fl(B) / 1e6:.1f} MB")
# R6
p99 = [med([ep[i]["cur_p99_ms"] for ep, _ in C]) / med([ep[i]["cur_p99_ms"] for ep, _ in B]) for i in range(14)]
rule("R6", med(p99) <= 1.15, f"median per-epoch p99 ratio {med(p99):.3f} (range {min(p99):.2f}..{max(p99):.2f})")
# R7
rs_ = lambda rs: med([ep[7]["restart_first_get_s"] for ep, _ in rs])
rule("R7", rs_(C) <= rs_(B) * 1.5 + .05, f"first GET after restart {rs_(C) * 1e3:.0f} / {rs_(B) * 1e3:.0f} ms")
print("\n".join(out))
print("ALL PASS" if ok else "SOME RULE FAILED")
