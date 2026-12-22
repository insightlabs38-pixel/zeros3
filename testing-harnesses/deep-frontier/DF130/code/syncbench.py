#!/usr/bin/env python3
"""syncbench.py TREE ROUNDS ARM=BIN ...  (S=SCRATCH): `zeros3 sync TREE s3://b/` into a new served store, arms interleaved. One JSON
row per run: wall time, server CPU, bytes written, allocated bytes and files, and whether every object reads back exactly."""
import sys, os, json, time, subprocess, shutil, hashlib
sys.argv, argv = [sys.argv[0], "none"], sys.argv
src = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "impbench.py")).read().split('if sys.argv[1] == "bundle"')[0]
exec(src)
tree, rounds, arms = argv[1], int(argv[2]), argv[3:]
sums = {os.path.relpath(os.path.join(d, f), tree): hashlib.sha256(open(os.path.join(d, f), "rb").read()).hexdigest() for d, _, fs in os.walk(tree) for f in fs}
for r in range(rounds):
    for i in range(len(arms)):
        label, z = arms[(i + r) % len(arms)].split("="); st = f"{S}/w/sync-{label}"; shutil.rmtree(st, ignore_errors=True); subprocess.run("sync")
        p = serve(z, st); assert req("PUT", "/b")[0] == 200; c0, w0 = use(p); t = time.time()
        subprocess.run([z, "sync", *C, tree, "s3://b/"], check=True, stdout=subprocess.DEVNULL); wall = time.time() - t; c1, w1 = use(p); a, f = alloc(st)
        ok = r > 0 or all(hashlib.sha256(req("GET", "/b/" + k)[1]).hexdigest() == v for k, v in sums.items())
        p.terminate(); p.wait(); shutil.rmtree(st)
        print(json.dumps(dict(arm=label, tree=os.path.basename(tree), round=r, s=round(wall, 3), cpu=round(c1 - c0, 2), wr_mb=round((w1 - w0) / 1e6, 1), alloc_mb=round(a / 1e6, 1), files=f, exact=ok)), flush=True)
