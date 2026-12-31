#!/usr/bin/env python3
"""DF243 lab: one application's four generations (a tree of files and a record index naming them), kept as an
independent copy by ZeroS3 (store -> archive, the candidate) and by the pin's way (tree archive + records export files),
and by Restic (files + a SQLite index, four snapshots). Each copy is restored into nothing and checked exactly.

  lab.py ZEROS3 PIN_ZEROS3 RESTIC DATA_DIR WORK OUT.jsonl     DATA_DIR: gen1..gen4 directories (authentic or control)
Measures bytes kept, wall time, CPU (user+sys of children) and peak RSS of each step, and checks the restored state.
"""
import hashlib, json, os, shutil, sqlite3, subprocess, sys, threading, time

Z, ZPIN, RESTIC, DATA, WORK, OUT = sys.argv[1:7]
GENS = sorted(d for d in os.listdir(DATA) if d.startswith("gen"))
UUID = lambda s: next(w for w in s.replace('"', ' ').split() if len(w) == 36 and w.count("-") == 4)


def run(cmd, env=None, **kw):
    """Runs one program; its own CPU (user+sys) and peak RSS from wait4, wall time around it."""
    t = time.perf_counter()
    p = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, env=env, **kw)
    got = {}
    readers = [threading.Thread(target=lambda k, f: got.__setitem__(k, f.read()), args=(k, f)) for k, f in (("out", p.stdout), ("err", p.stderr))]
    for r in readers:
        r.start()
    _, status, ru = os.wait4(p.pid, 0)
    wall = time.perf_counter() - t
    for r in readers:
        r.join()
    p.returncode = os.waitstatus_to_exitcode(status)
    out, err = got["out"].decode(), got["err"].decode()
    if p.returncode:
        raise SystemExit("%s: %s %s" % (cmd, out[-2000:], err[-2000:]))
    return out, {"wall_s": round(wall, 3), "cpu_s": round(ru.ru_utime + ru.ru_stime, 3), "peak_rss_mib": round(ru.ru_maxrss / 1024, 1)}


def du(path):
    n = 0
    for root, _, files in os.walk(path):
        for f in files:
            n += os.lstat(os.path.join(root, f)).st_blocks * 512
    return n


def files_of(d):
    out = {}
    for root, _, files in os.walk(d):
        for f in files:
            p = os.path.join(root, f)
            if os.path.islink(p):
                continue
            out[os.path.relpath(p, d)] = hashlib.sha256(open(p, "rb").read()).hexdigest()
    return out


def index_rows(d, gen):
    rows = files_of(d)
    return {"file/" + p: json.dumps({"sha256": s, "size": os.path.getsize(os.path.join(d, p))}, sort_keys=True) for p, s in rows.items()}


def emit(rec):
    rec["data"] = os.path.basename(DATA.rstrip("/"))
    with open(OUT, "a") as f:
        f.write(json.dumps(rec) + "\n")
    print(json.dumps(rec), flush=True)


shutil.rmtree(WORK, ignore_errors=True)
os.makedirs(WORK)
want = {g: (files_of(os.path.join(DATA, g)), index_rows(os.path.join(DATA, g), g)) for g in GENS}
logical = sum(sum(os.path.getsize(os.path.join(DATA, g, p)) for p in want[g][0]) for g in GENS)

# ---- ZeroS3: a store with the application, then one archive (candidate) ---------------------------------------
def build_store(z, store):
    out, _ = run([z, "tree", "create", "-store", store])
    tree = UUID(out)
    out, _ = run([z, "records", "create", "-store", store])
    rec = UUID(out)
    cost = {"wall_s": 0, "cpu_s": 0, "peak_rss_mib": 0}
    prev = {}
    for g in GENS:
        _, c = run([z, "tree", "sync", "-store", store, os.path.join(DATA, g), tree])
        rows = want[g][1]
        batch = os.path.join(WORK, "batch.jsonl")
        with open(batch, "w") as f:
            for k, v in rows.items():
                if prev.get(k) != v:
                    f.write(json.dumps({"op": "put", "key": k, "value": v}) + "\n")
            for k in prev:
                if k not in rows:
                    f.write(json.dumps({"op": "delete", "key": k}) + "\n")
        _, c2 = run([z, "records", "batch", "-store", store, rec, batch])
        prev = rows
        for k in ("wall_s", "cpu_s"):
            cost[k] = round(cost[k] + c[k] + c2[k], 3)
        cost["peak_rss_mib"] = max(cost["peak_rss_mib"], c["peak_rss_mib"], c2["peak_rss_mib"])
    return tree, rec, cost


for name, z in (("zeros3", Z), ("zeros3-pin", ZPIN)):
    store = os.path.join(WORK, name + ".store")
    tree, rec, load = build_store(z, store)
    copy = os.path.join(WORK, name + ".copy")
    os.makedirs(copy)
    if name == "zeros3":
        _, c = run([z, "archive", "create", "-store", store, "-all", "-out", os.path.join(copy, "all.zsa")])
    else:  # the pin: the tree's generations in an archive, the collection by its export files (all generations, one file)
        _, c = run([z, "archive", "create", "-store", store, "-tree", tree + "@all", "-out", os.path.join(copy, "tree.zsa")])
        _, c2 = run([z, "records", "export", "-store", store, rec, "-out", os.path.join(copy, "index.zrx")])
        c = {k: round(c[k] + c2[k], 3) if k != "peak_rss_mib" else max(c[k], c2[k]) for k in c}
    kept = du(copy)
    rest = os.path.join(WORK, name + ".restored")
    if name == "zeros3":
        _, r = run([z, "archive", "import", "-store", rest, os.path.join(copy, "all.zsa")])
    else:
        _, r = run([z, "archive", "import", "-store", rest, os.path.join(copy, "tree.zsa")])
        _, r2 = run([z, "records", "import", "-store", rest, os.path.join(copy, "index.zrx")])
        r = {k: round(r[k] + r2[k], 3) if k != "peak_rss_mib" else max(r[k], r2[k]) for k in r}
    # Check: every generation's files and index, from the restored store alone.
    ok = True
    gens, _ = run([z, "tree", "generations", "-store", rest, tree])
    for i, g in enumerate(GENS, start=1):
        d = os.path.join(WORK, "x")
        shutil.rmtree(d, ignore_errors=True)
        run([z, "tree", "export", "-store", rest, "-gen", str(i + 1), "-out", d, tree])
        ok &= files_of(d) == want[g][0]
        out, _ = run([z, "records", "scan", "-store", rest, rec, "-gen", str(i + 1), "-values", "-limit", "65536"])
        got = {}
        for l in out.splitlines():
            x = json.loads(l)
            if "key" in x:
                got[x["key"]] = x["value"]
        ok &= got == want[g][1]
    emit({"system": name, "logical_bytes": logical, "kept_bytes": kept, "store_bytes": du(store), "load": load, "copy": c, "restore": r,
          "restored_bytes": du(rest), "exact": ok})

# ---- Restic: the files and a SQLite index per generation, four snapshots ----------------------------------------
repo, src = os.path.join(WORK, "restic.repo"), os.path.join(WORK, "app")
env = dict(os.environ, RESTIC_PASSWORD="lab", RESTIC_CACHE_DIR=os.path.join(WORK, "restic.cache"))
run([RESTIC, "init", "-r", repo], env=env)
cost = {"wall_s": 0, "cpu_s": 0, "peak_rss_mib": 0}
for g in GENS:
    shutil.rmtree(src, ignore_errors=True)
    shutil.copytree(os.path.join(DATA, g), os.path.join(src, "files"), symlinks=True)
    db = sqlite3.connect(os.path.join(src, "index.db"))
    db.execute("create table records (key text primary key, value text) without rowid")
    db.executemany("insert into records values (?, ?)", sorted(want[g][1].items()))
    db.commit()
    db.close()
    _, c = run([RESTIC, "backup", "-r", repo, "--host", "lab", "--tag", g, "."], env=env, cwd=src)
    for k in ("wall_s", "cpu_s"):
        cost[k] = round(cost[k] + c[k], 3)
    cost["peak_rss_mib"] = max(cost["peak_rss_mib"], c["peak_rss_mib"])
kept = du(repo)
_, chk = run([RESTIC, "check", "-r", repo, "--read-data"], env=env)
ok, rcost = True, {"wall_s": 0, "cpu_s": 0, "peak_rss_mib": 0}
out, _ = run([RESTIC, "snapshots", "-r", repo, "--json"], env=env)
snaps = sorted(json.loads(out), key=lambda s: s["time"])
for g, sn in zip(GENS, snaps):
    d = os.path.join(WORK, "rx")
    shutil.rmtree(d, ignore_errors=True)
    _, c = run([RESTIC, "restore", "-r", repo, sn["id"], "--target", d], env=env)
    for k in ("wall_s", "cpu_s"):
        rcost[k] = round(rcost[k] + c[k], 3)
    rcost["peak_rss_mib"] = max(rcost["peak_rss_mib"], c["peak_rss_mib"])
    ok &= files_of(os.path.join(d, "files")) == want[g][0]
    db = sqlite3.connect(os.path.join(d, "index.db"))
    ok &= dict(db.execute("select key, value from records")) == want[g][1]
    db.close()
emit({"system": "restic", "logical_bytes": logical, "kept_bytes": kept, "copy": cost, "check": chk, "restore": rcost, "exact": ok})
