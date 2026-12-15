#!/usr/bin/env python3
# analyze.py RUN: writes RUN/metrics.json (FROZEN.md section 5) and prints a one-line summary.
import json, sys, os, csv, re, datetime
LS = {"get_small", "get_range", "head", "list", "put_small"}
def q(v, p):
    if not v: return None
    v = sorted(v); return v[min(len(v) - 1, int(p * len(v)))]
run = sys.argv[1]
s0 = json.load(open(run + "/status_start.json")); s1 = json.load(open(run + "/status_end.json"))
ld = json.load(open(run + "/load.json"))
wall = s1["t"] - s0["t"]
lat = {}; drops = {}; errs = {}; payload = 0; done = 0
for r in csv.DictReader(open(run + "/req.csv")):
    c = r["cls"]
    if r["drop"] == "true": drops[c] = drops.get(c, 0) + 1; continue
    if r["err"] == "true": errs[c] = errs.get(c, 0) + 1; continue
    done += 1
    l = float(r["end_ms"]) - float(r["intend_ms"])
    lat.setdefault(c, []).append(l)
    if c.startswith("put") or c == "ingest": payload += int(r["bytes"])
m = {"run": os.path.basename(run), "wall": wall, "completed": done, "completed_per_s": done / 20.0,
     "drops": sum(drops.values()), "errors": sum(errs.values()), "payload_bytes": payload}
for c, v in lat.items():
    m[c] = {"n": len(v), "p50": q(v, .5), "p95": q(v, .95), "p99": q(v, .99)}
lsv = [x for c in LS for x in lat.get(c, [])]
m["LS"] = {"n": len(lsv), "p50": q(lsv, .5), "p95": q(lsv, .95), "p99": q(lsv, .99)}
cpu = (s1["utime_us"] + s1["stime_us"] - s0["utime_us"] - s0["stime_us"]) / 1e6
m["cpu_s"] = cpu; m["cpu_cores"] = cpu / wall
m["cpu_s_per_gib"] = cpu / (payload / 2**30) if payload else None
dk = {k: s1["disk"].get(k, 0) - s0["disk"].get(k, 0) for k in s1["disk"]}
m["dev_bytes"] = dk.get("wr_sect", 0) * 512; m["dev_flushes"] = dk.get("flush", 0)
m["dev_per_payload"] = m["dev_bytes"] / payload if payload else None
m["io_util"] = dk.get("io_ms", 0) / 1000 / wall
puts = sum(len(lat.get(c, [])) for c in lat if c.startswith("put") or c == "ingest")
fs = sum(v["n"] - s0["sites"].get(k, {"n": 0})["n"] for k, v in s1["sites"].items())
m["fsync_per_put"] = fs / puts if puts else None
m["dirsync_exec"] = s1["dirsync_exec"] - s0["dirsync_exec"]
m["seg"] = {k: s1["seg"][k] - s0["seg"].get(k, 0) for k in s1["seg"]}
sd = {k: s1["sched"][k] - s0["sched"].get(k, 0) for k in s1["sched"]}
tot = sum(sd.values()) or 1
m["sched_gt1ms"] = sum(v for k, v in sd.items() if float(k) > 1000) / tot
ph = {}
for k, v in s1.get("phases", {}).items():
    a = s0["phases"].get(k, {"n": 0, "ns": 0}); n = v["n"] - a["n"]
    if n: ph[k] = (v["ns"] - a["ns"]) / n / (1 if k == "root_group_size" else 1e6)
m["phases"] = ph
m["client_lag_p99"] = ld.get("client_lag", {}).get("p99")
try: m["store_bytes_end"] = int(open(run + "/store_bytes_end").read())
except Exception: m["store_bytes_end"] = None
try:
    o = json.load(open(run + "/oracle.json")); m["oracle"] = o
    m["oracle_pass"] = bool(o.get("pass"))
except Exception: m["oracle_pass"] = None
# maintenance passes finishing inside the measured window
mp = {"passes": 0, "bytes_written": 0, "bytes_reclaimed": 0, "records_copied": 0, "writer_wait_ms": 0, "reader_wait_ms": 0}
for line in open(run + "/srv.log", errors="replace"):
    i = line.find("maintenance pass: {")
    if i < 0: continue
    try: j = json.loads(line[i + len("maintenance pass: "):])
    except Exception: continue
    fin = j.get("finished")
    if not fin: continue
    t = datetime.datetime.fromisoformat(fin.replace("Z", "+00:00")[:26] + "+00:00" if "." in fin else fin.replace("Z", "+00:00")).timestamp()
    if not (s0["t"] <= t <= s1["t"]): continue
    mp["passes"] += 1
    for k in ("bytes_written", "bytes_reclaimed", "records_copied", "writer_wait_ms", "reader_wait_ms"):
        mp[k] += j.get(k, 0) or 0
m["maint"] = mp
m["maint_progress"] = mp["bytes_reclaimed"] + mp["bytes_written"]
m["srv_errors"] = [l.strip()[:200] for l in open(run + "/srv.log", errors="replace") if re.search(r"fail|panic|error", l, re.I) and "maintenance pass" not in l][:10]
json.dump(m, open(run + "/metrics.json", "w"), indent=1)
f = lambda x: "-" if x is None else f"{x:.1f}"
print(f"{m['run']}: LS p99 {f(m['LS']['p99'])} put_small p50/p99 {f(m.get('put_small',{}).get('p50'))}/{f(m.get('put_small',{}).get('p99'))} "
      f"put_med p50/p99 {f(m.get('put_med',{}).get('p50'))}/{f(m.get('put_med',{}).get('p99'))} drops {m['drops']} err {m['errors']} "
      f"cpu/GiB {f(m['cpu_s_per_gib'])} fsync/put {m['fsync_per_put'] and round(m['fsync_per_put'],2)} sched>1ms {m['sched_gt1ms']:.3f} "
      f"oracle {m['oracle_pass']} lag99 {f(m['client_lag_p99'])} maint {mp['passes']}p/{m['maint_progress']>>20}MiB")
