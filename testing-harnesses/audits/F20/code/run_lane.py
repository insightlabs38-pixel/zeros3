#!/usr/bin/env python3
"""F20 lane driver: replays a lifecycle trace epoch by epoch on a fresh store. Per epoch: the epoch's writes (in-process
applier test binary), then maintenance as separate CLI processes of the lane's engine binary for that epoch
(authority optimize -apply every epoch; gc -apply after the prune epoch; gc + repack + compact at the relocation
epoch). One JSONL record per step: child CPU (user+sys), wall, max RSS, the optimize report's reuse counters, a
digest of the applied plan (changes list) for cross-lane plan identity, plan-cache allocation (st_blocks) and store
allocation without disposable caches. The plan-cache event log (ZEROS3_F20_PCLOG) is kept per lane.

usage: python3 -I run_lane.py LANE OUT_DIR TRACE CORPUS SPLIT SCHEDULE [ENV=VAL ...]
SCHEDULE: comma list of binary names per epoch range, e.g. "0-4:e0,5:e0p,6:e0,7:e0p,8-10:e1" (bin dir /home/user/f20/bin)
env: lane environment for the engine (ZEROS3_F20_IDENT, ZEROS3_F20_KINDS, ZEROS3_PLAN_CACHE, ...)"""
import hashlib, json, os, resource, shutil, subprocess, sys, time
LANE, OUT, TRACE, CORPUS, SPLIT, SCHED = sys.argv[1:7]
ENVX = dict(kv.split("=", 1) for kv in sys.argv[7:])
BIN = os.environ.get("F20_BIN", "/home/user/f20/bin")
STORE = os.path.join(os.environ.get("F20_RUN", "/home/user/f20/run"), LANE)
GC_EPOCHS = {int(x) for x in os.environ.get("F20_GC_EPOCHS", "16").split(",") if x}
REPACK_EPOCHS = {int(x) for x in os.environ.get("F20_REPACK_EPOCHS", "21").split(",") if x}
os.makedirs(OUT, exist_ok=True)
REC = os.path.join(OUT, f"lane-{LANE}.jsonl")
PCLOG = os.path.join(OUT, f"pclog-{LANE}.txt")
for p in (REC, PCLOG):
    if os.path.exists(p):
        os.remove(p)
shutil.rmtree(STORE, ignore_errors=True)
sched = {}
for part in SCHED.split(","):
    rng, b = part.split(":")
    a, _, z = rng.partition("-")
    for e in range(int(a), int(z or a) + 1):
        sched[e] = b
epochs = sorted({int(l.split("\t")[1]) for l in open(TRACE).readlines()[1:]} | set(sched))

def blocks(root, only=None, skip=("plan-cache", "remote-cache")):
    n = 0
    for d, ds, fs in os.walk(root):
        if only is None:
            ds[:] = [x for x in ds if x not in skip]
        for f in fs:
            try:
                n += os.lstat(os.path.join(d, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n

def emit(r):
    r.update(lane=LANE)
    with open(REC, "a") as f:
        f.write(json.dumps(r) + "\n")

def run(cmd, env):
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    t0 = time.perf_counter()
    p = subprocess.run(cmd, capture_output=True, text=True, env=env)
    wall = time.perf_counter() - t0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return p, wall, (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime), r1.ru_maxrss

base_env = dict(os.environ)
for k in list(base_env):
    if k.startswith("ZEROS3_"):
        del base_env[k]
eng_env = dict(base_env, ZEROS3_F20_PCLOG=PCLOG, **ENVX)
for e in range(max(epochs) + 1):
    b = sched.get(e)
    assert b, f"no binary for epoch {e}"
    env = dict(base_env, F20_TRACE=TRACE, F20_CORPUS=CORPUS, F20_SPLIT=SPLIT, F20_STORE=STORE, F20_EPOCH=str(e),
               F20_OUT=REC)
    p, wall, cpu, rss = run([os.path.join(BIN, "f20apply.test"), "-test.run", "^TestF20Apply$", "-test.count=1",
                             "-test.timeout", "0"], env)
    if p.returncode != 0:
        emit({"phase": "apply", "epoch": e, "rc": p.returncode, "err": (p.stdout + p.stderr)[-3000:]})
        sys.exit(1)
    steps = [["authority", "optimize", "-store", STORE, "-apply"]]
    if e in GC_EPOCHS:
        steps.append(["gc", "-store", STORE, "-apply"])
    if e in REPACK_EPOCHS:
        steps += [["gc", "-store", STORE, "-apply"], ["repack", "-store", STORE, "-apply", "-recompress", "-max-live-percent", "100"],
                  ["compact", "-store", STORE], ["gc", "-store", STORE, "-apply"]]
    for st in steps:
        with open(PCLOG, "a") as f:
            f.write(f"pass {LANE} {e} {b} {st[0]}\n")
        p, wall, cpu, rss = run([os.path.join(BIN, b)] + st, eng_env)
        rec = {"phase": st[0] if st[0] != "authority" else "optimize", "epoch": e, "bin": b, "rc": p.returncode,
               "wall_s": wall, "cpu_s": cpu, "maxrss_kb": rss, "alloc": blocks(STORE),
               "plancache": blocks(os.path.join(STORE, "plan-cache"), only=True)}
        if st[0] == "authority":
            try:
                rep = json.loads(p.stdout)
                rec["reuse"] = rep.get("reuse")
                for k in ("encodes", "encode_seconds", "candidate_seconds", "search_seconds", "apply_seconds", "applied",
                          "failed", "written", "nodes", "live", "seconds", "heap_mib", "analysis_reused"):
                    if k in rep:
                        rec[k] = rep[k]
                rec["current"] = (rep.get("current") or {}).get("bytes")
                rec["planned"] = (rep.get("planned") or {}).get("bytes")
                rec["changes"] = len(rep.get("changes") or [])
                rec["plan_sha"] = hashlib.sha256(json.dumps(rep.get("changes") or [], sort_keys=True).encode()).hexdigest()[:16]
            except Exception as ex:
                rec["report_err"] = str(ex)
        if p.returncode != 0:
            rec["stderr"] = p.stderr[-2000:]
        emit(rec)
        if p.returncode != 0:
            sys.exit(1)
emit({"phase": "end", "alloc": blocks(STORE), "plancache": blocks(os.path.join(STORE, "plan-cache"), only=True)})
