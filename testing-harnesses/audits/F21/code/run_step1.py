#!/usr/bin/env python3
"""F21 step 1 driver (rules: STEP1_RULES.md). For each arrival: BASE, RES and CDC lanes on fresh stores, the pristine
a87a40f engine with the plan cache off, maintenance as separate CLI processes, allocation measured without
plan-cache/remote-cache, full read-back of every version after the final maintenance. One JSON record per arrival.
usage: python3 -I run_step1.py ROOT OUT.jsonl WORKERS [package ...]"""
import csv, json, os, resource, shutil, subprocess, sys, time
from concurrent.futures import ProcessPoolExecutor
ROOT, OUTF, WORKERS = sys.argv[1], sys.argv[2], int(sys.argv[3])
ONLY = set(sys.argv[4:])
BIN = os.path.join(ROOT, "bin")
ENG, TST = os.path.join(BIN, "zeros3"), os.path.join(BIN, "f21.test")
ENV = {k: v for k, v in os.environ.items() if not k.startswith("ZEROS3_")}
ENV["ZEROS3_PLAN_CACHE"] = "off"
OPTX = os.environ.get("F21_OPT_ARGS", "").split()  # exploratory pricing sensitivity (not the frozen rule's lane)
TAG = os.environ.get("F21_TAG", "")

def blocks(root, skip=("plan-cache", "remote-cache")):
    n = 0
    for d, ds, fs in os.walk(root):
        ds[:] = [x for x in ds if x not in skip]
        for f in fs:
            try:
                n += os.lstat(os.path.join(d, f)).st_blocks * 512
            except FileNotFoundError:
                pass
    return n

def payload(root):
    n = 0
    for sub in ("packs", "chunks", "tiers"):
        for d, ds, fs in os.walk(os.path.join(root, sub)):
            for f in fs:
                if f.endswith(".json"):
                    continue
                try:
                    n += os.lstat(os.path.join(d, f)).st_blocks * 512
                except FileNotFoundError:
                    pass
    return n

def run(cmd, env, log):
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN)
    t0 = time.perf_counter()
    p = subprocess.run(cmd, capture_output=True, text=True, env=env)
    wall = time.perf_counter() - t0
    r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    log.write(f"$ {' '.join(cmd)}\nrc={p.returncode} wall={wall:.2f}\n{p.stdout[-4000:]}{p.stderr[-4000:]}\n")
    if p.returncode != 0:
        raise RuntimeError(f"{cmd[1:3]} rc={p.returncode}: {(p.stdout + p.stderr)[-800:]}")
    return (r1.ru_utime - r0.ru_utime) + (r1.ru_stime - r0.ru_stime), wall, p.stdout

def maint(store, log, optimize=True):
    steps = ([["authority", "optimize", "-store", store, "-apply"] + OPTX] if optimize else []) + [
        ["gc", "-store", store, "-apply"], ["repack", "-store", store, "-apply", "-recompress", "-max-live-percent", "100"],
        ["compact", "-store", store], ["gc", "-store", store, "-apply"]]
    cpu = wall = ocpu = 0.0
    for st in steps:
        c, w, _ = run([ENG] + st, ENV, log)
        cpu += c; wall += w
        if st[0] == "authority":
            ocpu = c
    return cpu, wall, ocpu

def apply(store, opsf, a, z, out, label, log):
    env = dict(ENV, F21_STORE=store, F21_OPS=opsf, F21_FROM=str(a), F21_TO=str(z), F21_OUT=out, F21_LABEL=label)
    c, w, _ = run([TST, "-test.run", "^TestF21Apply$", "-test.count=1", "-test.timeout", "0"], env, log)
    return c

def readback(store, opsf, z, out, label, log):
    env = dict(ENV, F21_STORE=store, F21_OPS=opsf, F21_TO=str(z), F21_OUT=out, F21_LABEL=label)
    run([TST, "-test.run", "^TestF21Read$", "-test.count=1", "-test.timeout", "0"], env, log)
    rec = [json.loads(l) for l in open(out) if '"F21_READ"' in l and json.loads(l)["label"] == label][-1]
    return rec

def one(job):
    r, mem = job
    p, v, b, l1, l2 = r["package"], r["version"], r["base"], r["live1"], r["live2"]
    aid = f"{p}@{v}{TAG}"
    wd = os.path.join(ROOT, "run", aid)
    shutil.rmtree(wd, ignore_errors=True); os.makedirs(wd)
    log = open(os.path.join(ROOT, "raw", "step1", "logs", aid + ".log"), "w")
    side = os.path.join(wd, "side.jsonl")
    ver = lambda x: sorted(mem[(p, x)].items())
    put = lambda x: [("put", path, os.path.join(ROOT, "corpus", p, x, path), sha) for path, (sz, sha) in ver(x)]
    live_paths = set(mem[(p, l1)]) | set(mem[(p, l2)])
    lanes = {
        "base": (put(l2) + put(l1), put(v)),
        "res": (put(b) + [("delete", path, "", "") for path, _ in ver(b) if path not in live_paths] + put(l2) + put(l1), put(v)),
    }
    out = dict(package=p, version=v, natural=b, live1=l1, live2=l2)  # lane records follow under "base", "res", "cdc"
    t0 = time.time()
    try:
        for lane, (pre, arr) in lanes.items():
            store = os.path.join(wd, lane)
            opsf = os.path.join(wd, lane + ".ops")
            with open(opsf, "w") as f:
                for o in pre + arr:
                    f.write("\t".join(o) + "\n")
            apply(store, opsf, 0, len(pre), side, lane, log)
            c0, w0, o0 = maint(store, log)
            m0, p0 = blocks(store), payload(store)
            apply(store, opsf, len(pre), len(pre) + len(arr), side, lane, log)
            m1pre = blocks(store)
            c1, w1, o1 = maint(store, log)
            m1, p1 = blocks(store), payload(store)
            rd = readback(store, opsf, len(pre) + len(arr), side, lane + "-read", log)
            out[lane] = dict(m0=m0, m1_ingest=m1pre, m1=m1, p0=p0, p1=p1, cpu0=c0, cpu1=c1, opt_cpu0=o0, opt_cpu1=o1, wall0=w0, wall1=w1,
                             read_objects=rd["objects"], read_bytes=rd["bytes"],
                             read_bad=rd["mismatch"] + rd["read_errors"] + rd["state_errors"])
            shutil.rmtree(store)
        store = os.path.join(wd, "cdc")
        opsf = os.path.join(wd, "cdc.ops")
        with open(opsf, "w") as f:
            for o in put(v):
                f.write("\t".join(o) + "\n")
        apply(store, opsf, 0, len(put(v)), side, "cdc", log)
        c, w, _ = maint(store, log, optimize=False)
        rd = readback(store, opsf, len(put(v)), side, "cdc-read", log)
        out["cdc"] = dict(m1=blocks(store), p1=payload(store), cpu1=c, read_objects=rd["objects"], read_bad=rd["mismatch"] + rd["read_errors"] + rd["state_errors"])
        vm = mem[(p, v)]
        lv = lambda x: mem[(p, x)]
        out["L_all"] = sum(sz for sz, _ in vm.values())
        out["L_v"] = sum(sz for path, (sz, sha) in vm.items() if lv(l1).get(path, (0, ""))[1] != sha and lv(l2).get(path, (0, ""))[1] != sha)
        out["L_b"] = sum(sz for sz, _ in lv(b).values())
        out["members_v"] = len(vm)
        out["ok"] = True
    except Exception as e:
        out["ok"] = False
        out["error"] = str(e)[-1500:]
    out["wall_s"] = time.time() - t0
    log.close()
    shutil.rmtree(wd, ignore_errors=True)
    return out

if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "raw", "step1", "logs"), exist_ok=True)
    mem = {}
    for m in csv.DictReader(open(os.path.join(ROOT, "raw", "members.tsv")), delimiter="\t"):
        mem.setdefault((m["package"], m["version"]), {})[m["path"]] = (int(m["size"]), m["sha256"])
    skip = {(s["package"], s["version"]) for s in csv.DictReader(open(os.path.join(ROOT, "raw", "skipped.tsv")), delimiter="\t")}
    done = set()
    if os.path.exists(OUTF):
        done = {(j["package"], j["version"]) for j in map(json.loads, open(OUTF)) if j.get("ok")}
    rows = [r for r in csv.DictReader(open(os.environ.get("F21_ARRIVALS", os.path.join(ROOT, "raw", "arrivals.tsv"))), delimiter="\t")
            if (r["package"], r["version"]) not in skip and (r["package"], r["version"]) not in done and (not ONLY or r["package"] in ONLY)]
    rows.sort(key=lambda r: (r["package"] != "typescript", r["package"]))
    with ProcessPoolExecutor(WORKERS) as ex:
        for res in ex.map(one, [(r, {k: mem[k] for k in mem if k[0] == r["package"]}) for r in rows]):
            with open(OUTF, "a") as f:
                f.write(json.dumps(res) + "\n")
            print(res["package"], res["version"], res["ok"], round(res["wall_s"], 1), res.get("error", "")[:200], flush=True)
