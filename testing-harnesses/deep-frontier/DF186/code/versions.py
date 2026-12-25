#!/usr/bin/env python3
"""DF186: what a limit admits of real successive versions. versions.py WORKDIR NEW LOAD FILES LIMIT_MB SCANSEC
FILES: a list of files, one line each "path key", put in order (one key again and again: retained versions).
The same limit as max_retained_bytes and as max_unique_bytes; then the store's size, what `budgets check` finds and a full verify."""
import json, os, shutil, subprocess, sys, time
sys.argv, (work, new, load, files, mb) = ["lab", sys.argv[1], sys.argv[2], sys.argv[2], sys.argv[3], "none"], sys.argv[1:6]
exec(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "lab.py")).read().split("big = ")[0])
puts = [w for l in open(files) for w in l.split()]
total = sum(os.path.getsize(p) for p in puts[::2])
for kind in ("max_retained_bytes", "max_unique_bytes"):
    d = os.path.join(work, "s"); shutil.rmtree(d, ignore_errors=True)
    pol = [{"name": "team", "members": ["b"], kind: int(float(mb) * 1e6)}]
    s = Server(new, d, pol); c0, t0 = s.cpu(), time.time()
    r = json.loads(client("files", "-bucket", "b", *puts)); el = time.time() - t0
    st = status(new); out = {"limit": kind, "MB": float(mb), "offered_MB": round(total / 1e6, 1), "accepted_MB": round(r["accepted_bytes"] / 1e6, 1), "status": r["status"],
        "seconds": round(el, 2), "cpu": round(s.cpu() - c0, 2), "scans": st["measurements"], "last_scan_ms": st["measure_ms"], "peak_mb": round(s.mem())}
    s.stop()
    out["disk_MB"] = round(sum(os.path.getsize(os.path.join(a, f)) for a, _, fs in os.walk(d) for f in fs) / 1e6, 1)
    pol[0]["max_unique_bytes"] = 1 << 50; p = os.path.join(work, "check.json"); json.dump({"version": 1, "scopes": pol}, open(p, "w"))
    chk = subprocess.run([new, "budgets", "check", "-store", d, p], capture_output=True, text=True)
    out["check"] = {k: round(v / 1e6, 1) for k, v in json.loads(chk.stdout)["scopes"][0]["used"].items()}; out["check"].pop("objects")
    out["verify"] = subprocess.run([new, "verify", "-deep", "-store", d], capture_output=True).returncode
    print(json.dumps(out), flush=True)
