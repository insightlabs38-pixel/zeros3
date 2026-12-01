#!/usr/bin/env python3
"""Summarize DF18 raw logs into raw/summary.tsv and print the scale tables.

  summarize.py RAW_DIR

Reads scale-<N>.log (canonical, ordinals, native ingest), runs-<N>.log
(fingerprint-run prototype) and admission*.log. The scale model is fitted
on the two smallest populations and validated on the larger ones before
any extrapolation is printed.
"""
import json, re, sys
from pathlib import Path


def rows(path):
    out = []
    for line in open(path):
        m = re.match(r"^(DF1[48]_[A-Z_]+) (\{.*\})$", line.strip())
        if m:
            out.append((m[1], json.loads(m[2])))
    return out


def pick(rs, tag, **kw):
    return [d for k, d in rs if k == tag and all(d.get(a) == b for a, b in kw.items())]


def main():
    raw = Path(sys.argv[1])
    table = []
    scales = sorted(int(p.stem.split("-")[1]) for p in raw.glob("scale-*.log"))
    for n in scales:
        rs = rows(raw / f"scale-{n}.log")
        rr = rows(raw / f"runs-{n}.log") if (raw / f"runs-{n}.log").exists() else []
        r = {"N": n}
        for temp in ("cold", "warm"):
            o = pick(rs, "DF18_OPEN", profile="canonical", temperature=temp)[0]
            r[f"canon_open_{temp}_s"] = o["elapsed_ns"] / 1e9
            r[f"canon_open_{temp}_cpu_s"] = o["cpu_ns"] / 1e9
        o = pick(rs, "DF18_OPEN", profile="canonical", temperature="warm")[0]
        r["records"] = o["records"]
        r["canon_resident_B_per_rec"] = o["resident_arrays"] / o["records"]
        r["canon_rss_B_per_rec"] = o["rss_delta"] / o["records"]
        r["canon_heap_B_per_rec"] = o["heap_delta"] / o["records"]
        r["canon_open_read_MB"] = pick(rs, "DF18_OPEN", profile="canonical", temperature="cold")[0]["io"]["read_bytes"] / 1e6
        for prof, src in (("canon", rs), ("ord", rs), ("runs", rr)):
            name = {"canon": "canonical", "ord": "ordinals", "runs": "runs"}[prof]
            for temp in ("warm", "cold"):
                for kind in ("positive", "negative", "near-miss"):
                    l = pick(src, "DF18_LOOKUP", profile=name, temperature=temp, kind=kind)
                    if l:
                        r[f"{prof}_{temp}_{kind}_p50_ns"] = l[0]["latency"]["p50_ns"]
                        r[f"{prof}_{temp}_{kind}_p99_ns"] = l[0]["latency"]["p99_ns"]
            for kind in ("positive", "negative"):
                b = pick(src, "DF18_BATCH", profile=name, kind=kind, workers=4)
                if b:
                    r[f"{prof}_batch4_{kind}_ns"] = b[0]["ns_per_lookup_wall"]
        ing = pick(rs, "DF18_INGEST")[0]
        r.update(canon_ingest_added=ing["added"], canon_copy_amp=ing["copy_amplification"],
                 canon_ingest_live_heap_after_MB=ing["live_heap_after"] / 1e6, canon_ingest_peak_heap_MB=ing["peak_heap"] / 1e6,
                 canon_ingest_peak_over_live=ing["peak_heap"] / ing["live_heap_after"],
                 canon_publish_p99_ms=ing["publish"]["p99_ns"] / 1e6, canon_publish_max_ms=ing["publish"]["max_ns"] / 1e6,
                 canon_reader_p999_us=ing["reader"]["p999_ns"] / 1e3, canon_reader_max_ms=ing["reader"]["max_ns"] / 1e6,
                 canon_probe_ns_per_new_chunk=ing["probe_ns_per_chunk"], canon_ingest_vmhwm_MB=ing["status"]["VmHWM"] / 1e6)
        ret = pick(rs, "DF18_RETIRE")[0]
        r.update(canon_purge_s=ret["elapsed_ns"] / 1e9, canon_purge_peak_heap_MB=ret["peak_heap"] / 1e6,
                 canon_purge_records_in=ret["purge_records_in"])
        ob = pick(rs, "DF14_BUILD_ORDINAL")[0]
        r.update(ord_build_s=ob["wall_ns"] / 1e9, ord_build_written_MB=ob["io"]["write_bytes"] / 1e6, ord_sidecar_MB=ob["wire_bytes"] / 1e6,
                 ord_build_peak_heap_MB=ob["peak_heap"] / 1e6)
        oo = pick(rs, "DF18_OPEN", profile="ordinals", temperature="cold")[0]
        r.update(ord_open_cold_s=oo["elapsed_ns"] / 1e9, ord_resident_B_per_rec=oo["resident_arrays"] / oo["records"])
        if rr:
            b = pick(rr, "DF18_BUILD_RUNS")[0]
            r.update(runs_build_s=b["wall_ns"] / 1e9, runs_build_cpu_s=b["cpu_ns"] / 1e9, runs_build_written_MB=b["run_bytes_written"] / 1e6,
                     runs_file_MB=b["final_bytes"] / 1e6, runs_build_peak_heap_MB=b["peak_heap"] / 1e6)
            o = pick(rr, "DF18_OPEN", profile="runs", temperature="cold")[0]
            r.update(runs_open_cold_s=o["elapsed_ns"] / 1e9, runs_open_read_MB=o["io"]["read_bytes"] / 1e6,
                     runs_resident_B_per_rec=o["resident_arrays"] / o["records"], runs_rss_B_per_rec=o["rss_delta"] / o["records"])
            i = pick(rr, "DF18_INGEST")[0]
            r.update(runs_write_amp=i["write_amplification"], runs_ingest_peak_heap_MB=i["peak_heap"] / 1e6,
                     runs_publish_p99_ms=i["publish"]["p99_ns"] / 1e6, runs_publish_max_ms=i["publish"]["max_ns"] / 1e6,
                     runs_reader_p999_us=i["reader"]["p999_ns"] / 1e3, runs_reader_max_ms=i["reader"]["max_ns"] / 1e6,
                     runs_probe_ns_per_chunk=i["probe_ns_per_chunk"], runs_after_ingest=i["runs_after"])
            reo = pick(rr, "DF18_OPEN", profile="runs", temperature="cold")[-1]
            r["runs_reopen_after_ingest_s"] = reo["elapsed_ns"] / 1e9
        table.append(r)
    keys = list(dict.fromkeys(k for r in table for k in r))
    with open(raw / "summary.tsv", "w") as f:
        f.write("metric\t" + "\t".join(str(r["N"]) for r in table) + "\n")
        for k in keys[1:]:
            f.write(k + "\t" + "\t".join(f"{r.get(k, ''):.4g}" if isinstance(r.get(k), float) else str(r.get(k, "")) for r in table) + "\n")
    print(open(raw / "summary.tsv").read())

    # Scale model: per-record linear fits from the two smallest scales,
    # validated on every larger one before extrapolation.
    if len(table) >= 3:
        print("model\tfit_on\tpredicted\tmeasured\terror")
        fits = {}
        for key in ("canon_open_cold_s", "canon_rss_B_per_rec", "runs_open_cold_s", "runs_resident_B_per_rec", "ord_build_s", "runs_build_s"):
            a, b = table[0], table[1]
            if key not in a or key not in b:
                continue
            if key.endswith("_per_rec"):
                slope, icpt = 0.0, (a[key] + b[key]) / 2  # constant per record
            else:
                slope = (b[key] - a[key]) / (b["records"] - a["records"])
                icpt = a[key] - slope * a["records"]
            fits[key] = (slope, icpt)
            for r in table[2:]:
                if key in r:
                    p = icpt + slope * r["records"]
                    print(f"{key}\t{a['N']},{b['N']}\t{p:.4g}\t{r[key]:.4g}\t{(p - r[key]) / r[key]:+.1%}")
        print("extrapolation (linear in records; validated above)")
        for n in (100_000_000, 1_000_000_000):
            print(n, {k: round(s * n + c, 3) if not k.endswith("_per_rec") else round(c, 2) for k, (s, c) in fits.items()})

    for p in sorted(raw.glob("admission*.log")):
        print(p.name)
        for k, d in rows(p):
            print(k, json.dumps(d))


if __name__ == "__main__":
    main()
