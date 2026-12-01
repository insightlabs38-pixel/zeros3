#!/usr/bin/env python3
"""Apply the frozen DF16 decision rules (FROZEN.md) to confirmation receipts.

usage: judge.py A_LOG[,A_LOG...] [B_LOG[,B_LOG...]] [REPLAN_LOG[,...]]
Comma-separated logs of one acquisition are merged (an interrupted run was
resumed by lane). Prints per-family tables and the verdict per candidate.
"""
import json, sys

COMPRESSIBLE = ["caniuse-json", "typescript-js", "sed-tar", "libcurl-so", "caniuse-db"]
CONTROLS = ["sed-xz", "pythia-dedup"]


def load(spec):
    d = {}
    for path in spec.split(","):
        for line in open(path, errors="replace"):
            kind, _, rest = line.partition(" ")
            if not rest.startswith("{"):
                continue
            try:
                r = json.loads(rest)
            except json.JSONDecodeError:
                continue
            k = (r.get("family"), r.get("lane"))
            e = d.setdefault(k, {})
            if kind == "DF8_CONTROL_ALLOC":
                e[r["state"]] = r["alloc"]
                e["form_" + r["state"]] = r["last_form"]
            elif kind == "DF8_SIGNED" and r.get("state") == "visible" and r.get("round") == 1:
                p = r.get("p50_p95_p99_ns", {})
                e["r4"] = p.get("range4", [None])[0]
                e["r64"] = p.get("range64", [None])[0]
            elif kind == "DF16_REPLAN":
                e["replan_" + r["state"]] = r["alloc"]
    return d


def judge(a, rp, cand):
    out, ok = [], {"storage": True, "access": True, "lifecycle": True}
    wins = 0
    for f in COMPRESSIBLE + CONTROLS:
        c, p = a.get((f, "delta")), a.get((f, cand))
        if not c or not p or "visible" not in c or "visible" not in p:
            out.append(f"  {f}: missing")
            ok["storage"] = False
            continue
        cv, pv = c["visible"], p["visible"]
        if pv > cv + 4096:
            ok["storage"] = False
        if f in COMPRESSIBLE and pv <= 0.98 * cv:
            wins += 1
        line = f"  {f:13} visible {cv:>10,} -> {pv:>10,} ({100*(pv-cv)/cv:+5.1f}%)"
        if p.get("pruned", 0) > 1.01 * c.get("pruned", 0) + 4096:
            ok["lifecycle"] = False
        line += f" pruned {c.get('pruned',0):>10,} -> {p.get('pruned',0):>10,}"
        if c.get("form_visible") == "delta" and c.get("r4") and p.get("r4"):
            r4, r64 = p["r4"] / c["r4"], p["r64"] / c["r64"]
            if r4 > 1.5 or r64 > 1.5:
                ok["access"] = False
            line += f" warm4 x{r4:.2f} warm64 x{r64:.2f}"
        else:
            line += f" (delta stays {c.get('form_visible')})"
        rc, rpp = rp.get((f, "delta"), {}), rp.get((f, cand), {})
        if "replan_replanned" in rc and "replan_replanned" in rpp:
            line += f" replanned {rc['replan_replanned']:,} -> {rpp['replan_replanned']:,}"
            if rpp["replan_replanned"] > rc["replan_replanned"] + 4096:
                ok["lifecycle"] = False
        out.append(line)
    if wins < 3:
        ok["storage"] = False
    out.append(f"  families with >=2% lower visible allocation: {wins} of {len(COMPRESSIBLE)} (rule: >=3)")
    return out, ok


def agreement(a, b):
    n = same = 0
    for k, e in a.items():
        if k[0] is None or k not in b:
            continue
        for s in ("visible", "snapshot", "pruned"):
            if s in e and s in b[k]:
                n += 1
                same += abs(e[s] - b[k][s]) <= 4096
    return same, n


def main():
    a = load(sys.argv[1])
    b = load(sys.argv[2]) if len(sys.argv) > 2 else {}
    rp = load(sys.argv[3]) if len(sys.argv) > 3 else {}
    for cand in ["delta-dict-coding", "delta-dictw-coding", "delta-dict-coding-alt", "delta-dict", "delta-coding"]:
        lines, ok = judge(a, rp, cand)
        print(cand)
        print("\n".join(lines))
        if b:
            s, n = agreement(a, b)
            ok["reproduction"] = n > 0 and s >= 0.95 * n
            print(f"  A/B allocation cells within one block: {s} of {n}")
        print("  rules:", ", ".join(f"{k}={'PASS' if v else 'FAIL'}" for k, v in ok.items()))


if __name__ == "__main__":
    main()
