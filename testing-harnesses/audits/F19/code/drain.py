#!/usr/bin/env python3
"""F19 drain: copy a lane's store, then run the maintenance chain as separate CLI processes (DF28 order):
[authority optimize -apply,] gc -apply, repack -apply -recompress -max-live-percent 100, compact, gc -apply,
verify -deep; per step wall, children CPU, max RSS, allocation without the disposable caches (plan-cache,
remote-cache). mode noopt = CDC-only maintenance (what the write-time action alone keeps); full = with optimize
(the eventual state). Optional read-back exactness (F19_READTEST = test binary, F19_TRACE = trace).
usage: python3 -I drain.py BIN SRC_STORE WORK_STORE OUT.jsonl LABEL noopt|full [--keep]"""
import json, os, resource, shutil, subprocess, sys, time
BIN, SRC, WORK, OUT, LABEL, MODE = sys.argv[1:7]
KEEP = "--keep" in sys.argv[7:]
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
         ["compact", "-store", WORK], ["gc", "-store", WORK, "-apply"], ["verify", "-store", WORK, "-deep"]]
if MODE == "full":
    steps.insert(0, ["authority", "optimize", "-store", WORK, "-apply"])
for st in steps:
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t0 = time.perf_counter()
    p = subprocess.run([BIN] + st, capture_output=True, text=True)
    wall = time.perf_counter() - t0; r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    rec = {"phase": st[0], "rc": p.returncode, "wall_s": wall, "cpu_s": (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime),
           "maxrss_kb": r1.ru_maxrss, "alloc": alloc(WORK)}
    if st[0] == "authority":
        try:
            rep = json.loads(p.stdout)
            rec["report"] = {k: rep.get(k) for k in ("encodes", "encode_seconds", "candidate_seconds", "search_seconds", "apply_seconds",
                                                    "applied", "failed", "written", "nodes", "live") if k in rep}
            rec["report"]["current"] = rep.get("current", {}).get("bytes"); rec["report"]["planned"] = rep.get("planned", {}).get("bytes")
            rec["report"]["cdc_only"] = rep.get("cdc_only", {}).get("bytes")
        except Exception as e:
            rec["report_err"] = str(e)
        with open(OUT + "." + LABEL + ".optimize.json", "w") as f: f.write(p.stdout)
    if st[0] == "verify":
        rec["verify_tail"] = (p.stdout + p.stderr).strip().splitlines()[-1:]
    if p.returncode != 0:
        rec["stderr"] = p.stderr[-2000:]
    emit(rec)
    if p.returncode != 0:
        sys.exit(1)
RT = os.environ.get("F19_READTEST")
if RT:
    env = dict(os.environ, F19_READ_STORE=WORK, F19_OUT=OUT, F19_LABEL=LABEL + ":" + MODE)
    t0 = time.perf_counter()
    p = subprocess.run([RT, "-test.run", "^TestF19Read$", "-test.count=1", "-test.timeout", "0"], capture_output=True, text=True, env=env)
    emit({"phase": "readtest", "rc": p.returncode, "wall_s": time.perf_counter() - t0, "tail": (p.stdout + p.stderr).strip().splitlines()[-3:]})
if not KEEP:
    shutil.rmtree(WORK, ignore_errors=True)
