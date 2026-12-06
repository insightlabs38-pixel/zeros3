#!/usr/bin/env python3
"""DF45 lane driver (after F20's run_lane.py): replays a trace epoch by epoch on a fresh store. Per epoch: the
epoch's puts (apply.test, in process), then `authority optimize -apply` as a separate CLI process of the lane's
binary for that epoch (every pass is a restart, with that epoch's executable). One JSONL record per pass: child
CPU (user+sys), wall, max RSS, the report's plan-cache counters, a digest of the applied changes (cross-lane plan
identity), plan-cache allocation (st_blocks) and store allocation without disposable caches. At the end: verify
-deep with the last binary and every object's SHA-256 through apply.test is not needed: the store is read back by
`zeros3 verify -deep -json`.
usage: python3 -I run_lane.py LANE OUT_DIR TRACE CORPUS BIN_DIR RUN_DIR SCHEDULE [ENV=VAL ...]
SCHEDULE: comma list "epochs:binary", e.g. "0-3:A,4-5:B,6:C,7-8:D,9:A,10-11:A2"."""
import hashlib, json, os, resource, shutil, subprocess, sys, time
LANE, OUT, TRACE, CORPUS, BIN, RUN, SCHED = sys.argv[1:8]
ENVX = dict(kv.split("=", 1) for kv in sys.argv[8:])
STORE = os.path.join(RUN, LANE)
os.makedirs(OUT, exist_ok=True)
REC = os.path.join(OUT, f"lane-{LANE}.jsonl")
if os.path.exists(REC):
    os.remove(REC)
shutil.rmtree(STORE, ignore_errors=True)
sched = {}
for part in SCHED.split(","):
    rng, b = part.split(":")
    a, _, z = rng.partition("-")
    for e in range(int(a), int(z or a) + 1):
        sched[e] = b

def blocks(root, only=False, skip=("plan-cache", "remote-cache")):
    n = 0
    for d, ds, fs in os.walk(root):
        if not only:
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

base_env = {k: v for k, v in os.environ.items() if not k.startswith("ZEROS3_")}
eng_env = dict(base_env, **ENVX)
for e in range(max(sched) + 1):
    b = sched[e]
    env = dict(base_env, DF45_TRACE=TRACE, DF45_CORPUS=CORPUS, DF45_STORE=STORE, DF45_EPOCH=str(e))
    p, wall, cpu, rss = run([os.path.join(BIN, "apply.test"), "-test.run", "^TestDF45Apply$", "-test.count=1"], env)
    if p.returncode != 0:
        emit({"phase": "apply", "epoch": e, "rc": p.returncode, "err": (p.stdout + p.stderr)[-3000:]})
        sys.exit(1)
    p, wall, cpu, rss = run([os.path.join(BIN, b), "authority", "optimize", "-store", STORE, "-apply"], eng_env)
    rec = {"phase": "optimize", "epoch": e, "bin": b, "rc": p.returncode, "wall_s": wall, "cpu_s": cpu, "maxrss_kb": rss,
           "alloc": blocks(STORE), "plancache": blocks(os.path.join(STORE, "plan-cache"), only=True)}
    try:
        rep = json.loads(p.stdout)
        rec["reuse"] = rep.get("reuse")
        for k in ("encodes", "encode_seconds", "applied", "failed", "nodes", "seconds"):
            if k in rep:
                rec[k] = rep[k]
        rec["planned"] = (rep.get("planned") or {}).get("bytes")
        rec["changes"] = len(rep.get("changes") or [])
        rec["plan_sha"] = hashlib.sha256(json.dumps(rep.get("changes") or [], sort_keys=True).encode()).hexdigest()[:16]
    except Exception as ex:
        rec["report_err"] = str(ex)
        rec["stdout"] = p.stdout[-1000:]
    if p.returncode != 0:
        rec["stderr"] = p.stderr[-2000:]
    emit(rec)
    if p.returncode != 0:
        sys.exit(1)
p, wall, cpu, rss = run([os.path.join(BIN, sched[max(sched)]), "verify", "-deep", "-json", "-store", STORE], eng_env)
v = {}
try:
    v = json.loads(p.stdout)
except Exception:
    pass
emit({"phase": "end", "alloc": blocks(STORE), "plancache": blocks(os.path.join(STORE, "plan-cache"), only=True),
      "verify_rc": p.returncode, "verify_ok": v.get("ok", v.get("OK")), "verify": {k: v[k] for k in list(v)[:12]} if isinstance(v, dict) else None})
