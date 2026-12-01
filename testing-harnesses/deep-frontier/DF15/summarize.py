#!/usr/bin/env python3
"""Summarize DF15 native receipts: allocation per state and signed reads.

Usage: summarize.py LOG [LOG ...]. Prints one TSV row per family, lane
and log: visible, snapshot and pruned allocation, then warm signed p50
latencies (ms) for 4 KiB, 64 KiB and whole reads (second warm round),
cold first-request latency per class, CPU per signed request and peak heap.
"""
import json, statistics, sys


def rows(path):
    out = {}
    for line in open(path, errors="replace"):
        kind, _, rest = line.partition(" ")
        if not rest.startswith("{"):
            continue
        try:
            r = json.loads(rest)
        except json.JSONDecodeError:
            continue
        key = (r.get("family"), r.get("lane"))
        d = out.setdefault(key, {})
        if kind == "DF8_CONTROL_ALLOC":
            d[r["state"]] = r["alloc"]
        elif kind == "DF8_SIGNED" and r.get("state") == "visible":
            d.setdefault("warm", []).append(r)
        elif kind == "DF8_SIGNED_COLD" and r.get("state") == "visible":
            lat = r.get("latency_ns", {}).get(r["cold_class"], [])
            if lat:
                d["cold_" + r["cold_class"]] = lat[0] / 1e6
        elif kind == "DF15_PEAK":
            d["heap_peak"] = r["heap_peak"]
        elif kind == "DF3OPT":
            d["opt_cpu_s"] = r["cpu_ns"] / 1e9
    return out


def main():
    print("log\tfamily\tlane\tvisible\tsnapshot\tpruned\tr4_p50_ms\tr64_p50_ms\twhole_p50_ms\tcold4_ms\tcold64_ms\tcoldwhole_ms\tcpu_ms_per_req\topt_cpu_s\theap_peak")
    for path in sys.argv[1:]:
        for (fam, lane), d in rows(path).items():
            if fam is None or "visible" not in d:
                continue
            warm = d.get("warm", [])
            w = warm[-1] if warm else {}
            p = w.get("p50_p95_p99_ns", {})
            n = sum(len(v) for v in w.get("latency_ns", {}).values()) or 1
            f = lambda k: "%.3f" % (p[k][0] / 1e6) if k in p else ""
            c = lambda k: "%.3f" % d[k] if k in d else ""
            print("\t".join(map(str, [path.split("/")[-1], fam, lane, d.get("visible"), d.get("snapshot", ""), d.get("pruned", ""),
                  f("range4"), f("range64"), f("whole"), c("cold_range4"), c("cold_range64"), c("cold_whole"),
                  "%.3f" % (w.get("cpu_ns", 0) / n / 1e6) if w else "", "%.1f" % d["opt_cpu_s"] if "opt_cpu_s" in d else "",
                  d.get("heap_peak", "")])))


if __name__ == "__main__":
    main()
