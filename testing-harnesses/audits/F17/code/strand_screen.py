#!/usr/bin/env python3
"""F17 track B stranding screen (post-holdout exploratory; no acceptance rule).
For each family (each release its own object and unit), each deletion mask (bit i deletes the i-th release in
manifest order): put all, optimize, delete masked, prune, reclaim, re-optimize, and the survivors optimized fresh;
base engine and research pin-free start. Masks: every oldest-k and newest-k, plus seeded random masks (or every
proper non-empty subset when the family has <= 8 releases). MODE (optional 6th field): full (every subset),
sample (oldest-k, newest-k and RANDOM seeded masks), random (RANDOM seeded masks only); default full if N <= 8.
Runs already marked ok in the log named by F17_SKIPLOG are skipped (resume after a stop).
usage: strand_screen.py OUT.jsonl JOBS FAMILY:CORPUS:MANIFEST:N[:RANDOM[:MODE]] ..."""
import itertools, os, random, shutil, subprocess, sys
from concurrent.futures import ThreadPoolExecutor
OUT, JOBS = sys.argv[1], int(sys.argv[2])
BIN = "/home/user/f17/bin/f17life2.test"
jobs = []
for spec in sys.argv[3:]:
    fam, corpus, man, n, *r = spec.split(":"); n = int(n); nr = int(r[0]) if r else 12
    mode = r[1] if len(r) > 1 else ("full" if n <= 8 else "sample")
    if mode == "full":
        masks = ["".join(b) for b in itertools.product("01", repeat=n) if 0 < b.count("1") < n]
    else:
        masks = ["1" * k + "0" * (n - k) for k in range(1, n)] + ["0" * (n - k) + "1" * k for k in range(1, n)] if mode == "sample" else []
        base = len(masks)
        rng = random.Random(f"F17-strand-{fam}")
        while len(masks) < base + nr:
            m = "".join(rng.choice("01") for _ in range(n))
            if 0 < m.count("1") < n and m not in masks:
                masks.append(m)
    for m in masks:
        for pf in ("0", "1"):
            jobs.append((fam, corpus, man, m, pf))
done = set()
if os.environ.get("F17_SKIPLOG") and os.path.exists(os.environ["F17_SKIPLOG"]):
    for line in open(os.environ["F17_SKIPLOG"]):
        p = line.split()
        if len(p) >= 4 and p[3] == "ok":
            done.add((p[0], p[1], p[2]))
jobs = [j for j in jobs if (j[0], j[3], j[4]) not in done]
def run(j):
    fam, corpus, man, m, pf = j
    work = f"/home/user/f17/lifes/{fam}-{m}-{pf}"
    env = dict(os.environ, F17L_CORPUS=corpus, F17L_MANIFEST=man, F17L_WORK=work, F17L_OUT=OUT, F17L_SCENARIO="units",
               F17L_FAMILY=fam, F17L_KEYS="distinct", F17L_DELETE="mask:" + m, F17L_POLICY="all", F17L_ORACLE="1", F17L_PINFREE=pf,
               ZEROS3_CHUNK_CACHE_MIB="0", ZEROS3_PLAN_CACHE="off")
    p = subprocess.run([BIN, "-test.run", "TestF17Life", "-test.count=1", "-test.timeout", "0"], env=env, capture_output=True, text=True, cwd="/home/user/f17/bin")
    if work.startswith("/home/user/f17/lifes/") and len(work) > len("/home/user/f17/lifes/") + 4:
        shutil.rmtree(work, ignore_errors=True)
    ok = p.stdout.strip().endswith("PASS")
    print(fam, m, pf, "ok" if ok else "FAIL " + p.stdout[-400:], flush=True)
with ThreadPoolExecutor(JOBS) as ex:
    list(ex.map(run, jobs))
