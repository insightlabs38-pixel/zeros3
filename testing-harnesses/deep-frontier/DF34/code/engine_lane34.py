#!/usr/bin/env python3
"""F18 engine maintained lane (DF28 order): copy an ingested store, then authority optimize -apply, gc, repack
-recompress, compact, gc, verify -deep, each a separate CLI process; receipts per step: wall, children CPU, max RSS,
allocation (st_blocks*512) with and without the disposable caches. Optional CPU profile of the optimize step.
usage: python3 -I engine_lane.py BIN INGESTED_STORE WORK_STORE OUT.jsonl LABEL [PROF.pprof] [-- extra optimize flags]"""
import json, os, resource, shutil, subprocess, sys, time
argv = sys.argv[1:]
extra = []
if "--" in argv:
    i = argv.index("--"); extra = argv[i+1:]; argv = argv[:i]
BIN, SRC, WORK, OUT, LABEL = argv[:5]
PROF = argv[5] if len(argv) > 5 else ""
def alloc(root, skip=()):
    n = 0
    for d, ds, fs in os.walk(root):
        ds[:] = [x for x in ds if x not in skip]
        for f in fs:
            try: n += os.lstat(os.path.join(d, f)).st_blocks * 512
            except FileNotFoundError: pass
    return n
def emit(rec):
    rec.update(label=LABEL, bin=os.path.basename(BIN))
    with open(OUT, "a") as f: f.write(json.dumps(rec) + "\n")
    print(json.dumps(rec), flush=True)
shutil.rmtree(WORK, ignore_errors=True)
subprocess.run(["cp", "-a", SRC, WORK], check=True)
emit({"phase": "start", "alloc": alloc(WORK), "alloc_auth": alloc(WORK, ("plan-cache", "remote-cache"))})
steps = [["authority", "optimize", "-store", WORK, "-apply"] + extra, ["gc", "-store", WORK, "-apply"],
         ["repack", "-store", WORK, "-apply", "-recompress", "-max-live-percent", "100"], ["compact", "-store", WORK],
         ["gc", "-store", WORK, "-apply"], ["verify", "-store", WORK, "-deep"]]
if os.environ.get("DF34_COLD"):
    steps += [["tier", "init", "-store", WORK, "-tier", "cold"], ["tier", "policy", "set", "-store", WORK, "-scope", "current", "-tier", "cold"],
              ["tier", "policy", "set", "-store", WORK, "-scope", "history", "-tier", "cold"], ["tier", "rebalance", "-store", WORK, "-apply"],
              ["gc", "-store", WORK, "-apply"], ["verify", "-store", WORK, "-deep"]]
if os.environ.get("F18_NOOPT"):
    steps = [st for st in steps if st[0] != "authority"]
for st in steps:
    env = dict(os.environ)
    if PROF and st[0] == "authority":
        env["ZEROS3_F18_CPUPROFILE"] = PROF
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t0 = time.perf_counter()
    p = subprocess.run([BIN] + st, capture_output=True, text=True, env=env)
    wall = time.perf_counter() - t0; r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    rec = {"phase": st[0] + (":" + st[1] if st[0] in ("authority", "tier") else ""), "rc": p.returncode, "wall_s": wall,
           "cpu_s": (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime), "maxrss_kb": r1.ru_maxrss,
           "alloc": alloc(WORK), "alloc_auth": alloc(WORK, ("plan-cache", "remote-cache"))}
    if st[0] == "authority":
        try:
            rep = json.loads(p.stdout)
            rec["report"] = {k: rep.get(k) for k in ("contents", "encodes", "encode_seconds", "candidate_seconds", "search_seconds",
                                                    "apply_seconds", "seconds", "published", "failed", "planned_bytes", "current_bytes",
                                                    "changes", "deltas", "reps") if k in rep}
        except Exception as e:
            rec["report_err"] = str(e)
        with open(OUT + "." + LABEL + ".optimize.json", "w") as f: f.write(p.stdout)
        if os.environ.get("F18_KEEP_STDERR"):
            with open(OUT + "." + LABEL + ".optimize.stderr", "w") as f: f.write(p.stderr)
    if st[0] == "verify":
        rec["verify_tail"] = (p.stdout + p.stderr).strip().splitlines()[-1:] 
    if p.returncode != 0:
        rec["stderr"] = p.stderr[-2000:]
    emit(rec)
    if p.returncode != 0:
        sys.exit(1)
RT = os.environ.get("F18_READTEST")
if RT:
    env = dict(os.environ, F18_READ_STORE=WORK, F18_OUT=OUT, F18_LABEL=LABEL)
    env.pop("GODEBUG", None)
    t0 = time.perf_counter()
    p = subprocess.run([RT, "-test.run", "^TestF18Read$", "-test.count=1", "-test.timeout", "0"], capture_output=True, text=True, env=env)
    emit({"phase": "readtest", "rc": p.returncode, "wall_s": time.perf_counter() - t0, "tail": (p.stdout + p.stderr).strip().splitlines()[-3:]})
