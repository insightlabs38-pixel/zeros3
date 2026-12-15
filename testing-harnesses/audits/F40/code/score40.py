#!/usr/bin/env python3
"""score40.py RUN.txt [...]: one TSV row per lab run (runs/<family>-<tag>.txt and .rec.tsv).
bh = allocated byte-hours over the lab clock (F40CHECK); bh_live = sum of tracked records' stored bytes x live hours;
dead_share = 1 - bh_live/bh; maint_w = bytes written by passes; dev_w = device write_bytes (ingest + maintenance);
copied = records copied by carries; packs_max/packs_end; pass_cpu = CPU seconds in pass steps; frag/cold/open from the end steps."""
import json, os, re, sys

def kv(line):
    return dict(f.split("=", 1) for f in line.rstrip("\n").split("\t") if "=" in f)

def one(path):
    r = {"run": os.path.basename(path)[:-4]}
    maint_w = maint_r = recs = packs_w = 0
    pass_cpu = 0.0; packs_max = 0; alloc_max = 0; last = {}
    for l in open(path):
        if l.startswith("F40PASS"):
            j = json.loads(l.split("\t")[2]); maint_w += j["C"]; maint_r += j["R"]; recs += j["Rec"]; packs_w += j["W"]
        elif l.startswith("F40STEP"):
            d = kv(l); step = l.split("\t")[2]
            packs_max = max(packs_max, int(d["packs"])); alloc_max = max(alloc_max, int(d["alloc"]))
            if step.startswith("pass"):
                pass_cpu += float(d["cpu"])
            last = d
            for k in ("files_mean", "files_p90", "runs_mean", "files_bw", "runs_bw", "amp", "cold_p50_us", "cold_p90_us", "open_ms", "pk_dead", "pk_live", "sg_dead", "units"):
                if k in d:
                    r[k] = d[k]
        elif l.startswith("F40CHECK"):
            d = kv(l); r["bh"] = float(d["byte_hours"]); r["dev_w"] = int(d["write_bytes"]); r["check"] = d["verify_deep"]
        elif l.startswith("--- FAIL") or l.startswith("panic"):
            r["check"] = "FAIL"
    r.update(maint_w=maint_w, maint_freed=maint_r, copied_recs=recs, packs_written=packs_w, packs_max=packs_max, packs_end=int(last.get("packs", 0)),
             alloc_end=int(last.get("alloc", 0)), alloc_max=alloc_max, pass_cpu=round(pass_cpu, 2))
    rec = path[:-4] + ".rec.tsv"
    if os.path.exists(rec):
        end_h = float(last.get("clock_h", 0)); live = 0.0; dead = 0.0; copied = 0
        for l in open(rec):
            f = l.split("\t")
            if f[0] == "sha":
                continue
            b, d = float(f[2]), float(f[5])
            if d < 0:
                d = end_h
            live += int(f[6]) * (d - b); copied += int(f[9])
            if float(f[5]) >= 0:
                fr = float(f[12]) if len(f) > 12 else -1
                dead += int(f[6]) * ((fr if fr >= 0 else end_h) - d)
        r["bh_live"] = live; r["bh_dead"] = dead
        r["dead_share"] = round(dead / r["bh"], 4) if r.get("bh") else None
        r["ovh_share"] = round(1 - (live + dead) / r["bh"], 4) if r.get("bh") else None
        r["rec_copied_bytes"] = copied
    return r

cols = ["run", "check", "bh", "dead_share", "ovh_share", "dev_w", "maint_w", "maint_freed", "copied_recs", "packs_written", "packs_max", "packs_end", "alloc_end",
        "pass_cpu", "files_mean", "files_bw", "runs_bw", "amp", "cold_p50_us", "open_ms", "pk_dead", "sg_dead"]
print("\t".join(cols))
for p in sys.argv[1:]:
    r = one(p)
    print("\t".join(str(r.get(c, "")) if not isinstance(r.get(c), float) else f"{r[c]:.4g}" for c in cols))
