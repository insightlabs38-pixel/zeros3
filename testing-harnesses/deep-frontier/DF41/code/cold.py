#!/usr/bin/env python3
"""DF41 cold economics: copy SRC, [optimize -apply], gc, repack -recompress, compact, gc; snapshot hot;
then cold tier init + policy (current, history) + rebalance. Receipts: per step rc, wall, child CPU, alloc
(st_blocks, excluding plan-cache and remote-cache). usage: cold.py BIN SRC WORK OUT LABEL noopt|full"""
import json, os, resource, shutil, subprocess, sys, time
BIN, SRC, WORK, OUT, LABEL, MODE = sys.argv[1:7]
def alloc(root):
    n = 0
    for d, ds, fs in os.walk(root):
        ds[:] = [x for x in ds if x not in ("plan-cache", "remote-cache")]
        for f in fs:
            try: n += os.lstat(os.path.join(d, f)).st_blocks * 512
            except FileNotFoundError: pass
    return n
def emit(rec):
    rec.update(label=LABEL, mode=MODE)
    with open(OUT, "a") as f: f.write(json.dumps(rec) + "\n")
shutil.rmtree(WORK, ignore_errors=True)
subprocess.run(["cp", "-a", SRC, WORK], check=True)
emit({"phase": "start", "alloc": alloc(WORK)})
steps = [["gc", "-store", WORK, "-apply"], ["repack", "-store", WORK, "-apply", "-recompress", "-max-live-percent", "100"],
         ["compact", "-store", WORK], ["gc", "-store", WORK, "-apply"], ["SNAP", WORK + ".hot"],
         ["tier", "init", "-store", WORK, "-tier", "cold"], ["tier", "policy", "set", "-store", WORK, "-scope", "current", "-tier", "cold"],
         ["tier", "policy", "set", "-store", WORK, "-scope", "history", "-tier", "cold"], ["tier", "rebalance", "-store", WORK, "-apply"],
         ["gc", "-store", WORK, "-apply"], ["verify", "-store", WORK, "-deep"]]
if MODE == "full":
    steps.insert(0, ["authority", "optimize", "-store", WORK, "-apply"])
for st in steps:
    if st[0] == "SNAP":
        shutil.rmtree(st[1], ignore_errors=True); subprocess.run(["cp", "-a", WORK, st[1]], check=True)
        emit({"phase": "hot", "alloc": alloc(WORK)}); continue
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t0 = time.perf_counter()
    p = subprocess.run([BIN] + st, capture_output=True, text=True)
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    rec = {"phase": " ".join(st[:2]) if st[0] in ("tier", "authority") else st[0], "rc": p.returncode, "wall_s": time.perf_counter() - t0,
           "cpu_s": (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime), "maxrss_kb": r1.ru_maxrss, "alloc": alloc(WORK)}
    if st[0] == "verify": rec["tail"] = (p.stdout + p.stderr).strip().splitlines()[-1:]
    if p.returncode != 0: rec["stderr"] = p.stderr[-1500:]
    emit(rec)
    if p.returncode != 0: sys.exit(1)
