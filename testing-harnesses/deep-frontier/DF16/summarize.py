#!/usr/bin/env python3
"""Summarize DF16 native receipts.

Usage: summarize.py LOG [LOG ...]. One TSV row per log, family and lane:
visible, snapshot and pruned allocation (and replan states when present),
warm signed p50/p95 latencies (ms) for 4 KiB, 64 KiB and whole reads
(second warm round), cold first-request latencies, CPU per signed request,
the DF16 read-work receipt per 4 KiB request (frames, program payload,
dictionary bytes rebuilt, CAS bytes fetched, CPU), optimize CPU and peak heap.
"""
import json, sys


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
        d = out.setdefault((r.get("family"), r.get("lane")), {})
        if kind == "DF8_CONTROL_ALLOC":
            d[r["state"]] = r["alloc"]
        elif kind == "DF16_REPLAN":
            d["replan_" + r["state"]] = r["alloc"]
        elif kind == "DF8_SIGNED" and r.get("state") == "visible":
            d.setdefault("warm", []).append(r)
        elif kind == "DF8_SIGNED_COLD" and r.get("state") == "visible":
            lat = r.get("latency_ns", {}).get(r["cold_class"], [])
            if lat:
                d["cold_" + r["cold_class"]] = lat[0] / 1e6
        elif kind == "DF16_READWORK" and r["size"] == 4096:
            d["rw"] = r
        elif kind == "DF16_LANE":
            d["heap_peak"] = r["heap_peak"]
        elif kind == "DF3OPT" and r.get("state") == "visible":
            d["opt_cpu_s"] = r["cpu_ns"] / 1e9
    return out


COLS = ["log", "family", "lane", "visible", "snapshot", "pruned", "replan_visible", "replan_retained", "replan_replanned",
        "r4_p50_ms", "r4_p95_ms", "r64_p50_ms", "whole_p50_ms", "cold4_ms", "cold64_ms", "coldwhole_ms", "cpu_ms_per_req",
        "rw4_frames", "rw4_prog_bytes", "rw4_dict_bytes", "rw4_piece_bytes", "rw4_cpu_ms", "rw4_p50_ms", "opt_cpu_s", "heap_peak"]


def main():
    print("\t".join(COLS))
    for path in sys.argv[1:]:
        for (fam, lane), d in rows(path).items():
            if fam is None or not ({"visible", "replan_visible"} & d.keys()):
                continue
            warm = d.get("warm", [])
            w = warm[-1] if warm else {}
            p = w.get("p50_p95_p99_ns", {})
            n = sum(len(v) for v in w.get("latency_ns", {}).values()) or 1
            f = lambda k, i=0: "%.3f" % (p[k][i] / 1e6) if k in p else ""
            c = lambda k: "%.3f" % d[k] if k in d else ""
            rw = d.get("rw", {})
            q = rw.get("requests", 1)
            vals = [path.split("/")[-1], fam, lane] + [d.get(k, "") for k in COLS[3:9]] + [
                f("range4"), f("range4", 1), f("range64"), f("whole"), c("cold_range4"), c("cold_range64"), c("cold_whole"),
                "%.3f" % (w.get("cpu_ns", 0) / n / 1e6) if w else ""]
            vals += ["%.2f" % (rw["frames"] / q), rw["program_payload_bytes"] // q, rw["dict_bytes"] // q, rw["piece_bytes"] // q,
                     "%.3f" % (rw["cpu_ns_per_request"] / 1e6), "%.3f" % (rw["p50_ns"] / 1e6)] if rw else [""] * 6
            vals += ["%.1f" % d["opt_cpu_s"] if "opt_cpu_s" in d else "", d.get("heap_peak", "")]
            print("\t".join(map(str, vals)))


if __name__ == "__main__":
    main()
