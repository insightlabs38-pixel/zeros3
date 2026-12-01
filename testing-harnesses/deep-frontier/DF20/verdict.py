#!/usr/bin/env python3
"""Evaluate the frozen DF20 rules (FROZEN.md) on held-out rows.

usage: verdict.py LIFECYCLE.jsonl INTERRUPT.jsonl C3.jsonl RECEIPTS.jsonl...

Prints one line per rule with PASS, FAIL or NOT RUN and the measured values.
"""
import json
import statistics as st
import sys
from collections import defaultdict


def load(path):
    try:
        return [json.loads(l) for l in open(path) if l.strip()]
    except FileNotFoundError:
        return []


def wb(io):
    return io["write_bytes"] - io["cancelled_write_bytes"]


def runs(rows):
    """Lifecycle totals per (policy, place): writes, cpu, final and mean alloc, background CPU."""
    out, epoch_alloc, bg = {}, defaultdict(dict), defaultdict(int)
    for r in rows:
        key = (r["policy"], r["place"])
        if r["kind"] == "DF20_PHASE":
            epoch_alloc[key][r["epoch"]] = r["alloc"]
            if r["phase"].split(":")[0] in ("optimize", "place"):
                bg[key] += r["cpu_ns"]
        elif r["kind"] == "DF20_LIFECYCLE":
            ea = [v for e, v in epoch_alloc[key].items() if e < r["epochs"]]
            out[key] = {"writes": wb(r["io"]), "cpu": r["cpu_ns"], "alloc": r["alloc"], "mean": sum(ea) / len(ea),
                        "bg_cpu": bg[key], "wa": r["write_amp"]}
    return out


def main():
    life, intr, c3 = load(sys.argv[1]), load(sys.argv[2]), load(sys.argv[3])
    receipts = [r for p in sys.argv[4:] for r in load(p)]
    res = runs(life)
    lines = []

    def rule(name, ok, detail):
        lines.append(f"{name:28} {'NOT RUN' if ok is None else ('PASS' if ok else 'FAIL'):8} {detail}")

    bad = [r for r in receipts if r["status"] != "PASS"]
    rule("1 correctness", None if not receipts else not bad,
         f"{len(receipts)} receipts, non-PASS: {[(r['env'].get('ZEROS3_DF20_POLICY'), r['status']) for r in bad]}")
    for pol, wmax in (("scoped", 0.90), ("settle", 1.00)):
        a, b = res.get((pol, "incremental")), res.get((pol, "full"))
        if not a or not b:
            rule(f"2-4 C1 {pol}", None, "missing run")
            continue
        w, f, m, c = a["writes"] / b["writes"], a["alloc"] / b["alloc"], a["mean"] / b["mean"], a["cpu"] / b["cpu"]
        rule(f"2 C1 writes {pol}", w <= wmax, f"{w:.3f} (<= {wmax}); WA {a['wa']:.3f} vs {b['wa']:.3f}")
        rule(f"3 C1 storage {pol}", f <= 1.02 and m <= 1.05, f"final {f:.3f} (<= 1.02), mean {m:.3f} (<= 1.05)")
        rule(f"4 C1 cpu {pol}", c <= 1.05, f"{c:.3f} (<= 1.05)")
    s, d, e = res.get(("settle", "incremental")), res.get(("deferred", "incremental")), res.get(("eager", "incremental"))
    if s and d and e:
        rule("5 C2 cost", s["bg_cpu"] <= 1.30 * d["bg_cpu"] and s["bg_cpu"] <= 0.50 * e["bg_cpu"],
             f"settle/deferred {s['bg_cpu']/d['bg_cpu']:.3f} (<= 1.30), settle/eager {s['bg_cpu']/e['bg_cpu']:.3f} (<= 0.50)")
        rule("6 C2 storage", s["mean"] <= 0.85 * d["mean"] and s["alloc"] <= 1.10 * e["alloc"],
             f"mean settle/deferred {s['mean']/d['mean']:.3f} (<= 0.85), final settle/eager {s['alloc']/e['alloc']:.3f} (<= 1.10)")
    else:
        rule("5-6 C2", None, "missing run")
    by = defaultdict(list)
    for r in c3:
        if r["kind"] == "DF20_INGEST":
            by[(r["clients"], r["arm"])].append(r)
    if by:
        ok, parts = True, []
        for c in sorted({k[0] for k in by}):
            a, b = by[(c, "reuse")], by[(c, "noreuse")]
            cpu = st.median(x["cpu_ns_per_mib"] for x in a) / st.median(x["cpu_ns_per_mib"] for x in b)
            thr = st.median(x["mb_per_s"] for x in a) / st.median(x["mb_per_s"] for x in b)
            ok &= cpu <= 1.00 and thr >= 0.97
            parts.append(f"c{c}: cpu {cpu:.3f} thr {thr:.3f} (n={len(a)}/{len(b)})")
        rule("7 C3 multipart", ok, "; ".join(parts))
    else:
        rule("7 C3 multipart", None, "no rows")
    restarts = [r for r in intr if r["kind"] == "DF20_PHASE" and r["phase"] == "restart"]
    done = [r for r in intr if r["kind"] == "DF20_LIFECYCLE"]
    rule("8 recovery", None if not intr else bool(restarts and done and restarts[0]["report"]["verified"]),
         f"restarts {len(restarts)} at epoch {[r['epoch'] for r in restarts]}, cause {[r['report']['cause'][:60] for r in restarts]}, completed {len(done)}")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
