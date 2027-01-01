#!/usr/bin/env python3
"""DF241 lab driver: the same built store (TestDF241Lab, phase build) in three copies.
  A  the rules: put, plan, run -plan, gc, repack (the operator's commands), with the plan's bytes checked by closures (phase closure)
  C  the rules, bounded: put, then run -max 4 until nothing more goes (restartable application)
  I  the incumbent: listings, a show of every generation to learn when it was replaced, retain -keep N per root, gc, repack
Every command is timed (wall, user, sys, peak RSS of the child); one JSON line per step goes to raw/lab.jsonl.

usage: lab.py ZEROS3 BUILT_STORE IDS.json DATA OUTDIR REPO   (REPO: the checkout, for the closure and transitions phases)
"""
import datetime as dt
import json
import os
import shutil
import subprocess
import sys
import time

Z, BUILT, IDS, DATA, OUT, REPO = sys.argv[1:7]
HERE = os.path.dirname(os.path.abspath(__file__))
LOG = open(os.path.join(OUT, "lab.jsonl"), "a")
RULES = {"rules": [
    {"id": "trees", "kind": "tree", "noncurrent_days": 90, "newer_noncurrent": 2},
    {"id": "ci", "owner": "ci", "noncurrent_days": 30, "newer_noncurrent": 1},
    {"id": "volumes", "kind": "volume", "noncurrent_days": 60},
]}
ids = json.load(open(IDS))


def timed(copy, step, args, **kw):
    """One operator command, with its rusage: a wrapper process reports getrusage(RUSAGE_CHILDREN) of the command."""
    wrap = [sys.executable, "-I", "-c",
            "import resource,subprocess,sys,json;p=subprocess.run(sys.argv[1:]);r=resource.getrusage(resource.RUSAGE_CHILDREN);"
            "sys.stderr.write('\\nRUSAGE '+json.dumps({'user_s':r.ru_utime,'sys_s':r.ru_stime,'maxrss_kib':r.ru_maxrss})+'\\n');sys.exit(p.returncode)"] + args
    t0 = time.monotonic()
    p = subprocess.run(wrap, capture_output=True, **kw)
    wall = time.monotonic() - t0
    ru = {}
    for line in p.stderr.decode().splitlines():
        if line.startswith("RUSAGE "):
            ru = json.loads(line[7:])
    rec = {"copy": copy, "step": step, "operator_command": True,
           "args": [os.path.basename(a) if a.startswith("/tmp/") else a for a in args[1:]], "exit": p.returncode, "wall_s": round(wall, 3), **ru}
    LOG.write(json.dumps(rec) + "\n")
    LOG.flush()
    if p.returncode != 0:
        sys.stderr.write(p.stderr.decode()[-3000:])
        raise SystemExit(f"{copy} {step} failed")
    return p.stdout.decode()


def note(copy, step, **kv):
    LOG.write(json.dumps({"copy": copy, "step": step, "operator_command": False, **kv}) + "\n")
    LOG.flush()


def allocated(d):
    a = n = 0
    for base, _, files in os.walk(d):
        for f in files:
            st = os.lstat(os.path.join(base, f))
            a += st.st_blocks * 512
            n += st.st_size
    return a, n


def verify(store, export=False):
    now = dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    args = [sys.executable, "-I", os.path.join(HERE, "verify.py"), Z, store, IDS, DATA, now] + (["--export"] if export else [])
    return json.loads(subprocess.run(args, check=True, capture_output=True).stdout)


def copy_of(name):
    d = os.path.join(os.path.dirname(BUILT), name)
    shutil.rmtree(d, ignore_errors=True)
    shutil.copytree(BUILT, d, symlinks=True)
    return d


def gotest(phase, **env):
    e = dict(os.environ, DF241_PHASE=phase, **env)
    out = subprocess.run(["go", "test", "-tags", "df241lab", "-run", "TestDF241Lab$", "-count=1", "-v", "."], cwd=REPO, env=e,
                         check=True, capture_output=True).stdout.decode()
    return json.loads([l for l in out.splitlines() if l.startswith("{")][0])


def main():
    rules = os.path.join(OUT, "rules.json")
    json.dump(RULES, open(rules, "w"), indent=1)
    res = {}

    # A: the rules.
    a = copy_of("A")
    before = allocated(a)
    timed("A", "put", [Z, "lifecycle", "generations", "put", "-store", a, rules])
    plan_f = os.path.join(OUT, "plan.json")
    timed("A", "plan", [Z, "lifecycle", "generations", "plan", "-store", a, "-out", plan_f])
    plan = json.load(open(plan_f))
    clo = gotest("closure", DF241_LAB=a, DF241_PLAN=plan_f)
    note("A", "closure", **clo)
    timed("A", "run", [Z, "lifecycle", "generations", "run", "-store", a, "-plan", plan_f])
    after_run = verify(a)
    timed("A", "gc", [Z, "gc", "-store", a, "-apply"])
    timed("A", "repack", [Z, "repack", "-store", a, "-apply", "-compression", "off"])
    after = allocated(a)
    # repack leaves packs that are mostly live (its -max-live-percent, 50 by default); a full pass takes the rest.
    timed("A", "repack-full", [Z, "repack", "-store", a, "-apply", "-compression", "off", "-max-live-percent", "100"])
    after_full = allocated(a)
    final = verify(a, export=True)
    held = {(r["id"], g["generation"]): g.get("why", []) for r in plan["roots"] for g in r.get("held", [])}
    res["A"] = {"before_allocated": before[0], "before_apparent": before[1], "after_allocated": after[0], "after_apparent": after[1],
                "after_full_repack_allocated": after_full[0], "after_full_repack_apparent": after_full[1], "plan_ends": plan["ends"], "plan_held": plan["held"], "held": {f"{k[0][:8]}@{k[1]}": v for k, v in held.items()},
                "released": plan.get("released"), "closure": clo, "verify_after_run": after_run, "verify_final": {k: v for k, v in final.items() if k != "roots"}}

    # C: bounded, restartable.
    c = copy_of("C")
    timed("C", "put", [Z, "lifecycle", "generations", "put", "-store", c, rules])
    rounds, last = 0, None
    while rounds < 30:
        timed("C", f"run-max-4-#{rounds + 1}", [Z, "lifecycle", "generations", "run", "-store", c, "-max", "4"])
        rounds += 1
        v = verify(c)
        state = {r: x["on_disk"] for r, x in v["roots"].items()}
        if state == last:
            break
        last = state
    res["C"] = {"rounds": rounds, "same_as_A": last == {r: x["on_disk"] for r, x in after_run["roots"].items()}}

    # I: the incumbent: what an operator does with retain -keep N today to reach the same age rule.
    i = copy_of("I")
    timed("I", "usage", [Z, "usage", "-store", i, "-json"])
    timed("I", "tree-list", [Z, "tree", "list", "-store", i])
    timed("I", "volume-list", [Z, "volume", "list", "-store", i])
    now = dt.datetime.now(dt.timezone.utc)
    rule = {ids["P"]: (90, 2), ids["B"]: (90, 2), ids["S"]: (30, 1), ids["V"]: (60, 0)}
    keeps = {}
    for root, kind in ((ids["P"], "tree"), (ids["B"], "tree"), (ids["S"], "tree"), (ids["V"], "volume")):
        gens = json.loads(timed("I", f"{kind}-generations", [Z, kind, "generations", "-store", i, root]))
        created = []
        for g in gens:
            show = json.loads(timed("I", f"{kind}-show", [Z, kind, "show", "-store", i, "-gen", str(g), root]))
            created.append(dt.datetime.fromisoformat((show.get("created_at") or show.get("created")).replace("Z", "+00:00")))
        days, newer = rule[root]
        # The rule ends generation k when the next one was published more than `days` before the last midnight, and it is not one of the
        # `newer` newest noncurrent; retain keeps the newest N, so N counts from the newest generation that stays.
        keep = len(gens)
        for k in range(len(gens) - 1):
            nxt = created[k + 1]
            due = dt.datetime(nxt.year, nxt.month, nxt.day, tzinfo=dt.timezone.utc) + dt.timedelta(days=days + 1)
            if due <= now and len(gens) - 1 - k > newer:
                keep = len(gens) - 1 - k
        keeps[root] = keep
        said = timed("I", f"{kind}-retain", [Z, kind, "retain", "-store", i, "-keep", str(keep), root])
        with open(os.path.join(OUT, "incumbent-retain.txt"), "a") as fh:
            fh.write(f"$ zeros3 {kind} retain -keep {keep} {root}\n{said}\n")
    after_i = verify(i)
    timed("I", "gc", [Z, "gc", "-store", i, "-apply"])
    timed("I", "repack", [Z, "repack", "-store", i, "-apply", "-compression", "off"])
    ai = allocated(i)
    res["I"] = {"keep": keeps, "after_allocated": ai[0], "after_apparent": ai[1],
                "same_as_A": {r: x["on_disk"] for r, x in after_i["roots"].items()} == {r: x["on_disk"] for r, x in after_run["roots"].items()},
                "on_disk": {r: x["on_disk"] for r, x in after_i["roots"].items()}}

    # E8: transitions.
    res["transitions"] = gotest("transitions", DF241_DATA=DATA)
    json.dump(res, open(os.path.join(OUT, "lab-result.json"), "w"), indent=1)
    print(json.dumps(res, indent=1))


if __name__ == "__main__":
    main()
