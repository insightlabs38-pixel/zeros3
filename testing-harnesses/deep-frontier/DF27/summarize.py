#!/usr/bin/env python3
"""Summarize DF27 lanes and evaluate the frozen rules (METHOD.md). usage: summarize.py RAWDIR"""
import json
import sys
from pathlib import Path


def rows(path, kind):
    if not path.exists():
        return []
    return [r for r in map(json.loads, path.read_text().splitlines()) if r.get("kind") == kind]


def main():
    raw = Path(sys.argv[1])
    life = {}
    for r in rows(raw / "lifecycle.jsonl", "DF27_LIFECYCLE"):
        life[(r["set"], r["policy"])] = r  # the last row of a lane wins
    epochs = {}
    for r in rows(raw / "lifecycle.jsonl", "DF27_EPOCH"):
        epochs.setdefault((r["set"], r["policy"]), {})[r["epoch"]] = r
    print("set      policy    mean MB  peak MB  final MB cache MB  WA    bgCPU s drain s  slices  max wait ep")
    for (st, pol), r in sorted(life.items()):
        wait = max((e.get("pending_epochs", 0) for e in epochs.get((st, pol), {}).values()), default=0)
        print(f"{st:8} {pol:9} {r['mean_store']/1e6:7.2f} {r['peak_alloc']/1e6:8.2f} {r['final_store']/1e6:8.2f} "
              f"{r['final_cache']/1e6:8.2f} {r['write_amp']:5.2f} {r['bg_cpu_ns']/1e9:8.1f} {r['drain_cpu_ns']/1e9:7.1f} "
              f"{r['slices']:6d} {max(wait, r.get('max_waited_epochs', 0)):9.2f}")
    print()
    ok_all = True
    for st in ("dev", "holdout"):
        g = {p: life.get((st, p)) for p in ("eager", "quiet", "bounded", "deferred", "none")}
        if not all(g[p] for p in ("eager", "bounded", "deferred")):
            print(f"{st}: lanes missing")
            ok_all = False
            continue
        b, d, e = g["bounded"], g["deferred"], g["eager"]
        wait = max([x.get("pending_epochs", 0) for x in epochs.get((st, "bounded"), {}).values()] + [b.get("max_waited_epochs", 0)])
        cpu = lambda r: r["bg_cpu_ns"] + r["drain_cpu_ns"]
        rules = [
            ("1 storage  bounded/deferred mean", b["mean_store"] / d["mean_store"], "<= 0.85", b["mean_store"] <= 0.85 * d["mean_store"]),
            ("2 cpu      bounded/eager bg+drain", cpu(b) / cpu(e), "<= 0.60", cpu(b) <= 0.60 * cpu(e)),
            ("3 service  bounded oldest pending (epochs)", wait, f"<= {b['max_delay'] + 1}", wait <= b["max_delay"] + 1),
            ("4 final    bounded/min(eager,deferred)", b["final_store"] / min(e["final_store"], d["final_store"]), "<= 1.05",
             b["final_store"] <= 1.05 * min(e["final_store"], d["final_store"])),
        ]
        for name, v, lim, ok in rules:
            ok_all &= ok
            print(f"{st:8} {name:42} {v:7.3f} {lim:8} {'PASS' if ok else 'FAIL'}")
    fg = rows(raw / "foreground.jsonl", "DF27_FOREGROUND")
    if fg:
        print("\nforeground lane            phase/kind      n     p50 ms  p95 ms  p99 ms  converged s")
        for r in fg:
            name = f"{r['lane']} y={r.get('yield') or 'off'} w={r['work_mib']} d={r['duty']}"
            for k in sorted(k for k in r if "/" in k):
                v = r[k]
                print(f"{name:26} {k:14} {v['n']:6d} {v['p50_ms']:7.1f} {v['p95_ms']:7.1f} {v['p99_ms']:7.1f}  {r['converged_s']:.1f}")
    print("\nfrozen lifecycle rules:", "PASS" if ok_all else "NOT ALL PASS")


if __name__ == "__main__":
    main()
