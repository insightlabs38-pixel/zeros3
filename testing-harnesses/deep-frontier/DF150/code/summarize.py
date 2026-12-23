#!/usr/bin/env python3
"""Tables of a held-out run: median (min-max) over the rounds. usage: summarize.py hold.jsonl"""
import collections, json, statistics as st, sys
rows = [json.loads(l[4:]) for l in open(sys.argv[1]) if l.startswith("LAB ")]
bad = [l for l in open(sys.argv[1]) if not l.startswith("LAB ")]
def val(r, k):
    v = r.get(k)
    if k.startswith("steps_") and v is not None: v = sum(v)
    return v
def fmt(vs, scale):
    vs = [v / scale for v in vs]; m = st.median(vs)
    f = lambda x: f"{x:.0f}" if x >= 100 else f"{x:.1f}" if x >= 10 else f"{x:.2f}"
    return f(m) if max(vs) - min(vs) < 0.005 * max(m, 1e-9) else f"{f(m)} ({f(min(vs))}-{f(max(vs))})"
M = 1e6
T = {"series": [("first_ms", "first ms", 1), ("first_cpu_ms", "first CPU ms", 1), ("steps_ms", "later ms", 1), ("steps_cpu_ms", "later CPU ms", 1), ("first_written", "first MB written", M),
      ("steps_written", "later MB written", M), ("settled", "settled MB", M), ("open_ms", "open ms", 1), ("read_last_ms", "read last ms", 1), ("rss_mb", "peak RSS MB", 1)],
     "file": [("ops_ms", "ops ms", 1), ("ops_cpu_ms", "ops CPU ms", 1), ("ops_written", "ops MB written", M), ("sync_us_p50", "sync p50 us", 1), ("sync_us_p99", "p99 us", 1), ("extents", "extents", 1),
      ("loose", "loose", 1), ("held", "held MB", M), ("settled", "settled MB", M), ("seqread_ms", "read all ms", 1), ("read4k_us_p50", "4K read p50 us", 1), ("read4k_us_p99", "p99 us", 1)],
     "trace": [("ops_ms", "ms", 1), ("ops_cpu_ms", "CPU ms", 1), ("bytes_in", "MB in", M), ("ops_written", "MB written", M), ("sync_us_p50", "sync p50 us", 1), ("sync_us_p99", "p99 us", 1), ("settled", "settled MB", M)],
     "scale": [("build_ms", "build ms", 1), ("edit_node_bytes", "map bytes per commit", 1), ("edit_us_p50", "commit p50 us", 1), ("edit_us_p99", "p99 us", 1), ("edit_us_max", "max us", 1), ("reopen_ms", "reopen ms", 1), ("walk_ms", "walk ms", 1), ("rss_mb", "peak RSS MB", 1)]}
T["meta"] = [("create_ms", "create ms", 1), ("alloc_created", "MB allocated", M)] + [(f"{p}_us_{q}", f"{p.replace('_', ' ')} {q} us", 1) for p in ("stat", "list", "rename_file", "rename_dir", "remove", "single") for q in ("p50", "p99")]
print(f"{len(rows)} runs, {len(bad)} failure lines"); print(*bad)
for lab, cols in T.items():
    g = collections.OrderedDict()
    for r in sorted((r for r in rows if r["lab"] == lab), key=lambda r: r["round"]): g.setdefault((r["tag"], r["arm"]), []).append(r)
    if not g: continue
    print(f"\n### {lab}\n"); keys = sorted(g, key=lambda k: (k[0].split()[0], k[1] != "tree", int(k[0].split()[-1]) if k[0].split()[-1].isdigit() else 0, k[0]))
    cell = lambda k, c, s: fmt([val(r, c) for r in g[k] if val(r, c) is not None], s) if any(val(r, c) is not None for r in g[k]) else ""
    if lab == "meta":
        print("| | " + " | ".join(f"{a} {t.split()[-1]}" for t, a in keys) + " |\n|---|" + "---|" * len(keys))
        for c, name, s in cols: print(f"| {name} | " + " | ".join(cell(k, c, s) for k in keys) + " |")
    else:
        print("| | " + " | ".join(n for _, n, _ in cols) + " |\n|---|" + "---|" * len(cols))
        for k in keys: print(f"| {k[0]}, {k[1]} | " + " | ".join(cell(k, c, s) for c, _, s in cols) + " |")
print("\nstates compared with their input after settling and reopening:", sum(r.get("exact", 0) for r in rows))
